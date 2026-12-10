const form = document.querySelector("#message-form");
const status = document.querySelector("#status");

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  const data = new FormData(form);
  const button = form.querySelector("button");
  status.className = "";
  status.textContent = "Sending...";
  button.disabled = true;

  try {
    const response = await fetch("/api/messages", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ author: data.get("author"), body: data.get("body") }),
    });
    const result = await response.json();
    if (!response.ok) throw new Error(result.error || "Message could not be sent");
    status.className = "success";
    status.textContent = `Sent as ${result.author}`;
    form.reset();
  } catch (error) {
    status.className = "error";
    status.textContent = error.message;
  } finally {
    button.disabled = false;
  }
});
