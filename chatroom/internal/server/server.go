package Server

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"sync"
)

// Client represents a single connected user.
type Client struct {
	Conn net.Conn    // the network connection
	Name string      // human-readable name (we use remote addr by default)
	Out  chan string // outgoing message queue for this client
}

// Server is the chat server (a hub + connection acceptor).
type Server struct {
	Addr       string               // address to listen on, e.g. ":8080"
	clients    map[net.Conn]*Client // currently connected clients
	register   chan *Client         // new clients are sent here
	unregister chan *Client         // clients leaving are sent here
	broadcast  chan string          // inbound messages to distribute to all clients
	mu         sync.Mutex           // protects the clients map
}

// New creates a Server configured to listen on addr.
func New(addr string) *Server {
	return &Server{
		Addr:       addr,
		clients:    make(map[net.Conn]*Client),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan string, 10),
	}
}

// Run starts listening and accepting connections. It blocks until the process exits.
func (s *Server) Run() error {
	ln, err := net.Listen("tcp", s.Addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	defer ln.Close()

	// start the hub goroutine that serializes register/unregister/broadcast handling
	go s.hub()

	for {
		conn, err := ln.Accept()
		if err != nil {
			// Accept errors are often transient; log and continue accepting.
			fmt.Println("accept error:", err)
			continue
		}

		// create the client and register it with the hub
		client := &Client{
			Conn: conn,
			Name: conn.RemoteAddr().String(),
			Out:  make(chan string, 8), // buffered so brief bursts don't block hub
		}
		s.register <- client

		// each client gets two goroutines:
		// - one that reads from the network and sends messages to the hub
		// - one that takes messages from the client's Out channel and writes to the network
		go s.handleWrite(client)
		go s.handleRead(client)
	}
}

// hub is the server's central event loop. It serializes changes to the clients map
// and forwards inbound messages to all connected clients.
func (s *Server) hub() {
	for {
		select {
		case c := <-s.register:
			s.mu.Lock()
			s.clients[c.Conn] = c
			s.mu.Unlock()
			// broadcast join notice
			s.broadcast <- fmt.Sprintf("*** %s joined\n", c.Name)

		case c := <-s.unregister:
			s.mu.Lock()
			if _, ok := s.clients[c.Conn]; ok {
				delete(s.clients, c.Conn)
				// close outgoing channel so handleWrite can finish
				close(c.Out)
				// broadcast leave notice
				s.broadcast <- fmt.Sprintf("*** %s left\n", c.Name)
			}
			s.mu.Unlock()

		case msg := <-s.broadcast:
			// send the message to every client's outgoing queue (non-blocking)
			s.mu.Lock()
			for _, cl := range s.clients {
				select {
				case cl.Out <- msg:
					// queued successfully
				default:
					// if the client's Out is full, we drop the message for that client
					// to avoid blocking the hub (simple back-pressure handling)
				}
			}
			s.mu.Unlock()
		}
	}
}

// handleRead reads lines from the client's network connection and forwards them
// to the server's broadcast channel. When reading fails (client disconnects), it unregisters.
func (s *Server) handleRead(c *Client) {
	defer func() {
		// ensure client removal and connection close
		s.unregister <- c
		c.Conn.Close()
	}()

	reader := bufio.NewReader(c.Conn)
	for {
		line, err := reader.ReadString('\n') // simple line-based protocol
		if err != nil {
			if err != io.EOF {
				fmt.Println("read error:", err)
			}
			return
		}
		// attach the client's name and send to hub
		s.broadcast <- fmt.Sprintf("%s: %s", c.Name, line)
	}
}

// handleWrite consumes messages from the client's Out channel and writes them to the network.
// It exits when the Out channel is closed (client unregistered).
func (s *Server) handleWrite(c *Client) {
	writer := bufio.NewWriter(c.Conn)
	for msg := range c.Out { // range exits when channel is closed
		_, err := writer.WriteString(msg)
		if err != nil {
			fmt.Println("write error:", err)
			return
		}
		// flush to ensure the client receives the data promptly
		if err := writer.Flush(); err != nil {
			fmt.Println("flush error:", err)
			return
		}
	}
}
