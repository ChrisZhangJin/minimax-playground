package main

const indexHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Video Generator</title>
<style>
  :root { color-scheme: dark; }
  * { box-sizing: border-box; }
  body {
    font-family: system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
    background: #0f1115; color: #e6e8eb; margin: 0;
    display: flex; justify-content: center; padding: 32px 16px;
  }
  .wrap { width: 100%; max-width: 720px; }
  h1 { font-size: 20px; margin: 0 0 20px; font-weight: 600; }
  label { display: block; font-size: 13px; color: #9aa0a6; margin: 14px 0 6px; }
  textarea, select {
    width: 100%; background: #1a1d23; color: #e6e8eb;
    border: 1px solid #2a2e37; border-radius: 8px; padding: 10px 12px;
    font-size: 14px; font-family: inherit;
  }
  textarea { min-height: 96px; resize: vertical; }
  .row { display: flex; gap: 12px; }
  .row > div { flex: 1; }
  button {
    margin-top: 18px; width: 100%; padding: 12px;
    background: #3b82f6; color: #fff; border: 0; border-radius: 8px;
    font-size: 15px; font-weight: 600; cursor: pointer;
  }
  button:disabled { background: #2a2e37; color: #6b7280; cursor: not-allowed; }
  #log {
    margin-top: 20px; font-size: 13px; color: #9aa0a6;
    background: #1a1d23; border: 1px solid #2a2e37; border-radius: 8px;
    padding: 12px; min-height: 44px; white-space: pre-wrap;
  }
  #log.error { color: #f87171; border-color: #7f1d1d; }
  video { margin-top: 18px; width: 100%; border-radius: 8px; background: #000; display: none; }
  a.dl { display: none; margin-top: 12px; color: #60a5fa; font-size: 13px; }
</style>
</head>
<body>
<div class="wrap">
  <h1>Video Generator</h1>
  <label for="prompt">Prompt</label>
  <textarea id="prompt" placeholder="Describe the video you want to generate..."></textarea>
  <div class="row">
    <div>
      <label for="model">Model</label>
      <select id="model">
        <option value="MiniMax-Hailuo-2.3">MiniMax-Hailuo-2.3</option>
        <option value="MiniMax-Hailuo-02" selected>MiniMax-Hailuo-02</option>
        <option value="T2V-01-Director">T2V-01-Director</option>
        <option value="T2V-01">T2V-01</option>
      </select>
    </div>
    <div>
      <label for="resolution">Resolution</label>
      <select id="resolution">
        <option value="768P" selected>768P</option>
        <option value="720P">720P</option>
        <option value="1080P">1080P</option>
      </select>
    </div>
    <div>
      <label for="duration">Duration (s)</label>
      <select id="duration">
        <option value="6" selected>6</option>
        <option value="10">10</option>
      </select>
    </div>
  </div>
  <button id="go">Generate Video</button>
  <div id="log">Enter a prompt and click Generate. Your daily quota is limited (3 videos/day).</div>
  <video id="player" controls></video>
  <a id="dl" class="dl" download>Download video</a>
</div>
<script>
const $ = (id) => document.getElementById(id);
const btn = $("go"), log = $("log"), player = $("player"), dl = $("dl");

function setLog(msg, isErr) {
  log.textContent = msg;
  log.classList.toggle("error", !!isErr);
}

btn.addEventListener("click", () => {
  const prompt = $("prompt").value.trim();
  if (!prompt) { setLog("Please enter a prompt.", true); return; }

  btn.disabled = true;
  player.style.display = "none";
  dl.style.display = "none";
  setLog("Starting...");

  fetch("/api/generate", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      prompt,
      model: $("model").value,
      resolution: $("resolution").value,
      duration: parseInt($("duration").value, 10),
    }),
  }).then(async (resp) => {
    if (!resp.ok) { throw new Error(await resp.text()); }
    const reader = resp.body.getReader();
    const decoder = new TextDecoder();
    let buf = "";
    while (true) {
      const { value, done } = await reader.read();
      if (done) break;
      buf += decoder.decode(value, { stream: true });
      let idx;
      while ((idx = buf.indexOf("\n\n")) !== -1) {
        const chunk = buf.slice(0, idx);
        buf = buf.slice(idx + 2);
        handleEvent(chunk);
      }
    }
  }).catch((e) => {
    setLog("Error: " + e.message, true);
    btn.disabled = false;
  });
});

function handleEvent(chunk) {
  let event = "message", data = "";
  for (const line of chunk.split("\n")) {
    if (line.startsWith("event: ")) event = line.slice(7);
    else if (line.startsWith("data: ")) data += line.slice(6);
  }
  let payload = {};
  try { payload = JSON.parse(data); } catch (_) {}
  if (event === "status") {
    setLog(payload.message || "Working...");
  } else if (event === "error") {
    setLog("Error: " + (payload.message || "unknown"), true);
    btn.disabled = false;
  } else if (event === "done") {
    setLog("Done. Video ready below.");
    player.src = payload.url;
    player.style.display = "block";
    dl.href = payload.url;
    dl.style.display = "inline";
    btn.disabled = false;
  }
}
</script>
</body>
</html>`
