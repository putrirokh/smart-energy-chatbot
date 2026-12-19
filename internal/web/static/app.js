const chatEl = document.getElementById("chat");
const form = document.getElementById("form");
const input = document.getElementById("question");
const sendBtn = document.getElementById("send");

function bubble(text, cls) {
  const div = document.createElement("div");
  div.className = "bubble " + cls;
  div.textContent = text;
  chatEl.appendChild(div);
  chatEl.scrollTop = chatEl.scrollHeight;
  return div;
}

let busy = false;

async function ask(question) {
  if (busy || !question.trim()) return;
  busy = true;
  sendBtn.disabled = true;

  bubble(question, "user");
  const thinking = bubble("AI is thinking…", "ai thinking");

  try {
    const res = await fetch("/api/chat", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ question }),
    });
    const data = await res.json();
    thinking.remove();
    if (res.ok && data.answer) {
      bubble(data.answer, "ai");
    } else {
      bubble(data.error || "Something went wrong.", "ai error");
    }
  } catch (err) {
    thinking.remove();
    bubble("Could not reach the server. Is it running?", "ai error");
  } finally {
    busy = false;
    sendBtn.disabled = false;
    input.focus();
  }
}

form.addEventListener("submit", (e) => {
  e.preventDefault();
  const q = input.value.trim();
  if (!q) return;
  input.value = "";
  ask(q);
});

document.querySelectorAll(".chip").forEach((chip) => {
  chip.addEventListener("click", () => ask(chip.textContent));
});

async function loadHistory() {
  try {
    const res = await fetch("/api/history");
    const history = await res.json();
    if (Array.isArray(history)) {
      history.forEach((qa) => {
        bubble(qa.question, "user");
        bubble(qa.answer || "I could not find that in the data.", "ai");
      });
    }
  } catch {
    // Starting without history is fine.
  }
}

loadHistory();
