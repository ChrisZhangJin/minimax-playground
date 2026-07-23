# MiniMax Playground

A self-hosted web UI for MiniMax's generative media models (video, image,
speech, music) — driven by your one Token Plan key entered in the browser.

## Try it

Open <http://localhost:8080/>, click the menu button (top right), paste
your `sk-cp-...` key, and Save. Then pick a tab:

| Tab | What it does | Cost note |
| --- | --- | --- |
| Video | text-to-video or image-to-video | **3 generations/day** — pick prompts deliberately |
| Image | text-to-image or character subject reference | RPM-limited, plenty of room |
| Speech | text-to-speech, voice + emotion | RPM-limited |
| Music | text-to-music, optional lyrics | ~2 minutes per song |

The server uses zero external dependencies (Go stdlib only).

## Features

- **Four modalities in one UI** — single Go binary serving an embedded page
- **Async video flow with live status** — the SSE progress bar shows
  `Preparing → Queueing → Processing → Success` then plays inline
- **Sync image / speech / music** — hex-encoded audio is decoded on the
  server and returned as a playable data URL
- **Per-session browser-held API key** — never persists on disk; refresh
  clears it
- **Image input** — upload a frame for video i2v, or a portrait for image
  character reference
- **Responsive** — works on phones, tablets, and desktops (breakpoints
  1024 / 768 / 375)

## Run from source

```bash
cd /root/workspace/minimax-playground
go build -o playground . && ./playground
# open http://localhost:8080
```

Or change the port:

```bash
PORT=8888 ./playground
```

## Run with Docker

```bash
docker build -t minimax-playground:local .
docker run -d --name minimax-playground \
  -p 8080:8080 --restart unless-stopped \
  minimax-playground:local
```

Open <http://localhost:8080/>.

This machine already runs the service from `/opt/compose_service/minimax-playground/`
if you want a live reference. See [DEPLOY.md](DEPLOY.md) for that layout.

## Quick API reference

All routes are `POST /api/{video|image|speech|music}` and require an
`X-API-Key` header. Without it, every route returns `401`.

```bash
curl -X POST http://localhost:8080/api/speech \
  -H 'X-API-Key: sk-cp-...' \
  -H 'Content-Type: application/json' \
  -d '{"text":"Hello","voice_id":"female-tianmei"}'
```

Video is async: the response is a Server-Sent Events stream. Image,
speech, music are sync JSON.

## Architecture

See [DESIGN.md](DESIGN.md) for the full design notes — modalities,
two response patterns (async vs sync), access & quota notes, and the
build phases that produced this codebase.

## Files

- `main.go` — Go server: key from request header, four handlers, SSE
  for video, hex-decode for audio
- `index.go` — embedded HTML/CSS/JS frontend (single file, no build step)
- `go.mod` / `Dockerfile` / `docker-compose.yaml` / `.dockerignore` —
  packaging
