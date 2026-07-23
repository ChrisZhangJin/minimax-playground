package main

const indexHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>MiniMax Playground</title>
<link rel="preconnect" href="https://fonts.googleapis.com">
<link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&display=swap" rel="stylesheet">
<style>
  :root {
    color-scheme: dark;
    --bg: #0b0c10;
    --surface: #14161c;
    --surface-2: #1a1d24;
    --border: #262a33;
    --fg: #e8eaed;
    --fg-muted: #8b909a;
    --fg-dim: #626873;
    --primary: #7c3aed;
    --secondary: #6366f1;
    --accent: #ec4899;
    --danger: #f87171;
    --warn: #f59e0b;
    --ring: #a78bfa;
    --grad: linear-gradient(135deg, #7c3aed 0%, #ec4899 100%);
    --radius: 10px;
  }
  * { box-sizing: border-box; }
  body {
    font-family: "Inter", system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
    background: var(--bg); color: var(--fg); margin: 0;
    display: flex; justify-content: center; padding: 40px 16px;
    -webkit-font-smoothing: antialiased;
  }
  .wrap { width: 100%; max-width: 720px; }
  h1 {
    font-size: 24px; margin: 0 0 4px; font-weight: 700; letter-spacing: -0.02em;
    background: var(--grad); -webkit-background-clip: text; background-clip: text;
    -webkit-text-fill-color: transparent; width: fit-content;
  }
  .sub { font-size: 13px; color: var(--fg-muted); margin: 0 0 24px; }
  .topbar { display: flex; justify-content: space-between; align-items: flex-start; gap: 16px; }
  .menu { position: relative; flex: none; }
  .menu-btn {
    background: var(--surface); color: var(--fg-muted); border: 1px solid var(--border);
    border-radius: var(--radius); width: 40px; height: 40px; cursor: pointer;
    display: inline-flex; align-items: center; justify-content: center;
    transition: color .2s ease, border-color .2s ease;
  }
  .menu-btn:hover { color: var(--fg); border-color: var(--primary); }
  .menu-btn:focus-visible { outline: 2px solid var(--ring); outline-offset: 2px; }
  .menu-panel {
    position: absolute; top: 48px; right: 0; width: 280px; z-index: 20;
    background: var(--surface-2); border: 1px solid var(--border); border-radius: var(--radius);
    padding: 14px; box-shadow: 0 12px 32px rgba(0,0,0,.5); animation: fade .18s ease;
  }
  .menu-title { font-size: 14px; font-weight: 600; color: var(--fg); margin-bottom: 6px; }
  .menu-panel input { margin-top: 10px; }
  .menu-row { display: flex; align-items: center; justify-content: space-between; margin-top: 10px; }
  .key-state { font-size: 12px; color: var(--fg-dim); }
  .key-state.set { color: #34d399; }
  .menu-save {
    background: var(--grad); color: #fff; border: 0; border-radius: 8px;
    padding: 7px 16px; font-size: 13px; font-weight: 600; cursor: pointer; font-family: inherit;
  }
  .menu-save:hover { filter: brightness(1.1); }
  .menu-save:focus-visible { outline: 2px solid var(--ring); outline-offset: 2px; }
  .tabs { display: flex; gap: 2px; margin-bottom: 24px; border-bottom: 1px solid var(--border); }
  .tab {
    padding: 10px 18px; font-size: 14px; font-weight: 500; color: var(--fg-muted); cursor: pointer;
    border: 0; background: none; border-bottom: 2px solid transparent;
    transition: color .2s ease, border-color .2s ease; font-family: inherit;
  }
  .tab:hover { color: var(--fg); }
  .tab.active { color: var(--fg); border-image: var(--grad) 1; border-bottom-width: 2px; border-bottom-style: solid; }
  .panel { display: none; animation: fade .25s ease; }
  .panel.active { display: block; }
  @keyframes fade { from { opacity: 0; transform: translateY(4px); } to { opacity: 1; transform: none; } }
  label { display: block; font-size: 13px; font-weight: 500; color: var(--fg-muted); margin: 16px 0 6px; }
  textarea, select, input[type=text], input[type=file] {
    width: 100%; background: var(--surface); color: var(--fg);
    border: 1px solid var(--border); border-radius: var(--radius); padding: 11px 13px;
    font-size: 14px; font-family: inherit; transition: border-color .2s ease, box-shadow .2s ease;
  }
  textarea:focus, select:focus, input:focus {
    outline: none; border-color: var(--primary);
    box-shadow: 0 0 0 3px rgba(124,58,237,.25);
  }
  textarea { min-height: 92px; resize: vertical; line-height: 1.5; }
  input[type=file] { cursor: pointer; color: var(--fg-muted); }
  .row { display: flex; gap: 12px; }
  .row > div { flex: 1; min-width: 0; }
  button.go {
    margin-top: 20px; width: 100%; padding: 13px;
    background: var(--grad); color: #fff; border: 0; border-radius: var(--radius);
    font-size: 15px; font-weight: 600; cursor: pointer; font-family: inherit;
    transition: filter .2s ease, transform .1s ease;
    display: inline-flex; align-items: center; justify-content: center; gap: 8px;
  }
  button.go:hover:not(:disabled) { filter: brightness(1.1); }
  button.go:active:not(:disabled) { transform: translateY(1px); }
  button.go:disabled { background: var(--surface-2); color: var(--fg-dim); cursor: not-allowed; }
  button.go:focus-visible { outline: 2px solid var(--ring); outline-offset: 2px; }
  .spinner {
    width: 15px; height: 15px; border: 2px solid rgba(255,255,255,.35);
    border-top-color: #fff; border-radius: 50%; animation: spin .7s linear infinite;
    display: none;
  }
  button.go.loading .spinner { display: inline-block; }
  @keyframes spin { to { transform: rotate(360deg); } }
  .note { font-size: 12px; color: var(--warn); margin-top: 10px; }
  .hint { font-size: 12px; color: var(--fg-dim); margin-top: 5px; line-height: 1.5; }
  .log {
    margin-top: 20px; font-size: 13px; color: var(--fg-muted);
    background: var(--surface); border: 1px solid var(--border); border-radius: var(--radius);
    padding: 12px 14px; min-height: 20px; white-space: pre-wrap;
    display: flex; align-items: center; gap: 9px;
  }
  .log.working { color: var(--fg); border-color: rgba(124,58,237,.4); }
  .log.error { color: var(--danger); border-color: rgba(248,113,113,.4); }
  .log .dot {
    width: 8px; height: 8px; border-radius: 50%; background: var(--primary); flex: none;
    display: none;
  }
  .log.working .dot { display: block; animation: pulse 1.2s ease-in-out infinite; }
  @keyframes pulse { 0%,100% { opacity: .35; transform: scale(.8); } 50% { opacity: 1; transform: scale(1.15); } }
  .result { margin-top: 16px; }
  video, audio, img { width: 100%; border-radius: var(--radius); background: #000; display: block; margin-bottom: 8px; }
  img { object-fit: contain; }
  .result a { color: var(--accent); font-size: 13px; text-decoration: none; }
  .result a:hover { text-decoration: underline; }
  @media (prefers-reduced-motion: reduce) {
    *, *::before, *::after { animation-duration: .001ms !important; transition-duration: .001ms !important; }
  }

  /* Responsive: 1024 / 768 / 375 design-library breakpoints */
  @media (max-width: 1024px) {
    h1 { font-size: 22px; }
    .wrap { max-width: 640px; }
  }
  @media (max-width: 768px) {
    body { padding: 24px 14px; }
    .wrap { max-width: 100%; }
    h1 { font-size: 20px; }
    .sub { font-size: 12px; margin-bottom: 18px; }
    .tabs { overflow-x: auto; scrollbar-width: none; }
    .tabs::-webkit-scrollbar { display: none; }
    .tab { padding: 10px 14px; font-size: 13px; }
    .row { flex-direction: column; gap: 0; }
    .menu-panel { width: calc(100vw - 56px); right: -8px; }
    textarea { min-height: 80px; }
  }
  @media (max-width: 375px) {
    body { padding: 16px 12px; }
    h1 { font-size: 18px; }
    button.go { padding: 12px; font-size: 14px; }
    .log { padding: 10px 12px; }
  }
</style>
</head>
<body>
<div class="wrap">
  <div class="topbar">
    <div>
      <h1>MiniMax Playground</h1>
      <p class="sub">Generate video, images, speech and music with your Token Plan key.</p>
    </div>
    <div class="menu">
      <button class="menu-btn" id="menu-btn" aria-label="Menu" aria-haspopup="true" aria-expanded="false">
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><line x1="4" y1="7" x2="20" y2="7"/><line x1="4" y1="12" x2="20" y2="12"/><line x1="4" y1="17" x2="20" y2="17"/></svg>
      </button>
      <div class="menu-panel" id="menu-panel" role="menu" hidden>
        <div class="menu-title">API Key</div>
        <div class="hint" style="margin-top:0">Stored in memory for this session only. Cleared on refresh.</div>
        <input type="password" id="key-input" placeholder="sk-cp-..." autocomplete="off">
        <div class="menu-row">
          <span class="key-state" id="key-state">Not set</span>
          <button class="menu-save" id="key-save">Save</button>
        </div>
      </div>
    </div>
  </div>

  <div class="tabs">
    <button class="tab active" data-tab="video">Video</button>
    <button class="tab" data-tab="image">Image</button>
    <button class="tab" data-tab="speech">Speech</button>
    <button class="tab" data-tab="music">Music</button>
  </div>

  <!-- VIDEO -->
  <div class="panel active" id="panel-video">
    <label>Prompt</label>
    <textarea id="v-prompt" placeholder="Describe the video..."></textarea>
    <div class="row">
      <div>
        <label>Model</label>
        <select id="v-model">
          <option value="MiniMax-Hailuo-2.3">MiniMax-Hailuo-2.3</option>
          <option value="MiniMax-Hailuo-02" selected>MiniMax-Hailuo-02</option>
          <option value="T2V-01-Director">T2V-01-Director</option>
        </select>
      </div>
      <div>
        <label>Resolution</label>
        <select id="v-resolution">
          <option value="768P" selected>768P</option>
          <option value="720P">720P</option>
          <option value="1080P">1080P</option>
        </select>
      </div>
      <div>
        <label>Duration (s)</label>
        <select id="v-duration"><option value="6" selected>6</option><option value="10">10</option></select>
      </div>
    </div>
    <label>First frame image (optional)</label>
    <input type="file" id="v-image" accept="image/jpeg,image/png,image/webp">
    <div class="hint">Image-to-video: the video starts from this frame and animates according to your prompt. Any image works.</div>
    <div class="result" id="preview-video"></div>
    <button class="go" data-modal="video"><span class="spinner"></span>Generate Video</button>
    <div class="note">&#9888; Video is limited to 3 generations/day. Each takes 1-3 min.</div>
    <div class="log" id="log-video"><span class="dot"></span><span class="msg">Enter a prompt and generate.</span></div>
    <div class="result" id="result-video"></div>
  </div>

  <!-- IMAGE -->
  <div class="panel" id="panel-image">
    <label>Prompt</label>
    <textarea id="i-prompt" placeholder="Describe the image..."></textarea>
    <div class="row">
      <div>
        <label>Model</label>
        <select id="i-model">
          <option value="image-01" selected>image-01</option>
          <option value="image-01-live">image-01-live</option>
        </select>
      </div>
      <div>
        <label>Aspect ratio</label>
        <select id="i-aspect">
          <option value="1:1" selected>1:1</option>
          <option value="16:9">16:9</option>
          <option value="9:16">9:16</option>
          <option value="4:3">4:3</option>
          <option value="3:4">3:4</option>
        </select>
      </div>
      <div>
        <label>Count</label>
        <select id="i-n"><option>1</option><option>2</option><option>3</option><option>4</option></select>
      </div>
    </div>
    <label>Character reference (optional)</label>
    <input type="file" id="i-image" accept="image/jpeg,image/png">
    <div class="hint">Portrait subject reference only: upload a single frontal photo of a <b>person</b> to place them in a new scene described by your prompt. This is NOT general image editing or style transfer &mdash; landscapes or objects may be rejected or ignored.</div>
    <div class="result" id="preview-image"></div>
    <button class="go" data-modal="image"><span class="spinner"></span>Generate Image</button>
    <div class="log" id="log-image"><span class="dot"></span><span class="msg">Enter a prompt and generate.</span></div>
    <div class="result" id="result-image"></div>
  </div>

  <!-- SPEECH -->
  <div class="panel" id="panel-speech">
    <label>Text</label>
    <textarea id="s-text" placeholder="Text to speak aloud..."></textarea>
    <div class="row">
      <div>
        <label>Model</label>
        <select id="s-model">
          <option value="speech-2.8-hd" selected>speech-2.8-hd</option>
          <option value="speech-2.8-turbo">speech-2.8-turbo</option>
        </select>
      </div>
      <div>
        <label>Voice</label>
        <select id="s-voice">
          <option value="male-qn-qingse" selected>male-qn-qingse</option>
          <option value="female-chengshu">female-chengshu</option>
          <option value="female-tianmei">female-tianmei</option>
        </select>
      </div>
      <div>
        <label>Emotion</label>
        <select id="s-emotion">
          <option value="">(default)</option>
          <option value="happy">happy</option>
          <option value="sad">sad</option>
          <option value="angry">angry</option>
          <option value="calm">calm</option>
        </select>
      </div>
    </div>
    <button class="go" data-modal="speech"><span class="spinner"></span>Generate Speech</button>
    <div class="log" id="log-speech"><span class="dot"></span><span class="msg">Enter text and generate.</span></div>
    <div class="result" id="result-speech"></div>
  </div>

  <!-- MUSIC -->
  <div class="panel" id="panel-music">
    <label>Prompt (style / mood)</label>
    <textarea id="m-prompt" placeholder="e.g. upbeat indie folk, hopeful, acoustic guitar"></textarea>
    <label>Lyrics (optional &mdash; leave empty to auto-generate)</label>
    <textarea id="m-lyrics" placeholder="Leave empty and lyrics will be generated from the prompt."></textarea>
    <label>Model</label>
    <select id="m-model">
      <option value="music-3.0" selected>music-3.0</option>
      <option value="music-2.6">music-2.6</option>
    </select>
    <button class="go" data-modal="music"><span class="spinner"></span>Generate Music</button>
    <div class="log" id="log-music"><span class="dot"></span><span class="msg">Enter a prompt and generate.</span></div>
    <div class="result" id="result-music"></div>
  </div>
</div>

<script>
const $ = (id) => document.getElementById(id);

// MiniMax API key, held in memory for this session only.
let apiKey = "";

const menuBtn = $("menu-btn"), menuPanel = $("menu-panel");
function toggleMenu(open) {
  const show = open === undefined ? menuPanel.hidden : open;
  menuPanel.hidden = !show;
  menuBtn.setAttribute("aria-expanded", String(show));
  if (show) $("key-input").focus();
}
menuBtn.addEventListener("click", (e) => { e.stopPropagation(); toggleMenu(); });
document.addEventListener("click", (e) => {
  if (!menuPanel.hidden && !menuPanel.contains(e.target) && e.target !== menuBtn) toggleMenu(false);
});
document.addEventListener("keydown", (e) => { if (e.key === "Escape") toggleMenu(false); });

function refreshKeyState() {
  const el = $("key-state");
  if (apiKey) { el.textContent = "Key set ✓"; el.classList.add("set"); }
  else { el.textContent = "Not set"; el.classList.remove("set"); }
}
$("key-save").addEventListener("click", () => {
  apiKey = $("key-input").value.trim();
  refreshKeyState();
  toggleMenu(false);
});
$("key-input").addEventListener("keydown", (e) => { if (e.key === "Enter") $("key-save").click(); });
refreshKeyState();

document.querySelectorAll(".tab").forEach((t) => {
  t.addEventListener("click", () => {
    document.querySelectorAll(".tab").forEach((x) => x.classList.remove("active"));
    document.querySelectorAll(".panel").forEach((x) => x.classList.remove("active"));
    t.classList.add("active");
    $("panel-" + t.dataset.tab).classList.add("active");
  });
});

function setLog(modal, msg, state) {
  const el = $("log-" + modal);
  el.querySelector(".msg").textContent = msg;
  el.classList.toggle("error", state === "error");
  el.classList.toggle("working", state === "working");
}
function setResult(modal, html) { $("result-" + modal).innerHTML = html; }
function setBusy(btn, busy) {
  btn.disabled = busy;
  btn.classList.toggle("loading", busy);
}
function btnFor(modal) { return document.querySelector('button.go[data-modal="' + modal + '"]'); }

// Holds the selected image as a base64 data URL, per modal.
const uploaded = { video: "", image: "" };

function wireUpload(modal, inputId, previewId) {
  const input = $(inputId);
  if (!input) return;
  input.addEventListener("change", () => {
    const file = input.files[0];
    if (!file) { uploaded[modal] = ""; $(previewId).innerHTML = ""; return; }
    const reader = new FileReader();
    reader.onload = () => {
      uploaded[modal] = reader.result;
      $(previewId).innerHTML = '<img src="' + reader.result + '" style="max-height:160px">';
    };
    reader.readAsDataURL(file);
  });
}
wireUpload("video", "v-image", "preview-video");
wireUpload("image", "i-image", "preview-image");

document.querySelectorAll("button.go").forEach((btn) => {
  btn.addEventListener("click", () => run(btn.dataset.modal, btn));
});

function run(modal, btn) {
  if (!apiKey) {
    setLog(modal, "Set your API key first — open the menu (top right).", "error");
    toggleMenu(true);
    return;
  }
  if (modal === "video") return runVideo(btn);
  return runSync(modal, btn);
}

async function runSync(modal, btn) {
  const payloads = {
    image: () => ({ prompt: $("i-prompt").value.trim(), model: $("i-model").value, aspect_ratio: $("i-aspect").value, n: parseInt($("i-n").value, 10), image_file: uploaded.image }),
    speech: () => ({ text: $("s-text").value.trim(), model: $("s-model").value, voice_id: $("s-voice").value, emotion: $("s-emotion").value }),
    music: () => ({ prompt: $("m-prompt").value.trim(), lyrics: $("m-lyrics").value.trim(), model: $("m-model").value }),
  };
  const body = payloads[modal]();
  const primary = body.prompt !== undefined ? body.prompt : body.text;
  if (!primary) { setLog(modal, "Please fill in the input first.", "error"); return; }

  setBusy(btn, true);
  setResult(modal, "");
  setLog(modal, "Generating...", "working");
  try {
    const resp = await fetch("/api/" + modal, {
      method: "POST",
      headers: { "Content-Type": "application/json", "X-API-Key": apiKey },
      body: JSON.stringify(body),
    });
    const data = await resp.json();
    if (!resp.ok) throw new Error(data.error || "request failed");
    setLog(modal, "Done.", "idle");
    if (modal === "image") {
      setResult(modal, (data.urls || []).map((u) => '<img src="' + u + '">').join(""));
    } else {
      setResult(modal, '<audio controls src="' + data.audio + '"></audio>');
    }
  } catch (e) {
    setLog(modal, "Error: " + e.message, "error");
  } finally {
    setBusy(btn, false);
  }
}

function runVideo(btn) {
  const prompt = $("v-prompt").value.trim();
  if (!prompt) { setLog("video", "Please enter a prompt.", "error"); return; }
  setBusy(btn, true);
  setResult("video", "");
  setLog("video", "Starting...", "working");
  fetch("/api/video", {
    method: "POST",
    headers: { "Content-Type": "application/json", "X-API-Key": apiKey },
    body: JSON.stringify({ prompt, model: $("v-model").value, resolution: $("v-resolution").value, duration: parseInt($("v-duration").value, 10), first_frame_image: uploaded.video }),
  }).then(async (resp) => {
    if (!resp.ok) throw new Error(await resp.text());
    const reader = resp.body.getReader();
    const decoder = new TextDecoder();
    let buf = "";
    while (true) {
      const { value, done } = await reader.read();
      if (done) break;
      buf += decoder.decode(value, { stream: true });
      let idx;
      while ((idx = buf.indexOf("\n\n")) !== -1) {
        handleVideoEvent(buf.slice(0, idx));
        buf = buf.slice(idx + 2);
      }
    }
  }).catch((e) => {
    setLog("video", "Error: " + e.message, "error");
    setBusy(btn, false);
  });
}

function handleVideoEvent(chunk) {
  let event = "message", data = "";
  for (const line of chunk.split("\n")) {
    if (line.startsWith("event: ")) event = line.slice(7);
    else if (line.startsWith("data: ")) data += line.slice(6);
  }
  let p = {};
  try { p = JSON.parse(data); } catch (_) {}
  if (event === "status") {
    setLog("video", p.message || "Working...", "working");
  } else if (event === "error") {
    setLog("video", "Error: " + (p.message || "unknown"), "error");
    setBusy(btnFor("video"), false);
  } else if (event === "done") {
    setLog("video", "Done. Video ready below.", "idle");
    setResult("video", '<video controls src="' + p.url + '"></video><a href="' + p.url + '" download>Download</a>');
    setBusy(btnFor("video"), false);
  }
}
</script>
</body>
</html>`
