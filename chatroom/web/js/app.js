const messagesDiv = document.getElementById('messages');
const input = document.getElementById('input');
const sendBtn = document.getElementById('send');

sendBtn.addEventListener('click', () => {
    const msg = input.value.trim();
    if (!msg) return;

    const p = document.createElement('p');
    p.textContent = "You: " + msg;
    messagesDiv.appendChild(p);
    input.value = "";
});

input.addEventListener('keydown', (e) => {
    if (e.key === "Enter") sendBtn.click();
});
