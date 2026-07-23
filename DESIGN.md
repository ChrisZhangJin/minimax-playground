# MiniMax Playground — Design

A self-hosted web app to explore MiniMax's generative-media models with one Token Plan
key. Chat/LLM is intentionally out of scope; this is a **media** playground.

## Modalities

| Tab    | Endpoint                       | Pattern | Result form                      |
| ------ | ------------------------------ | ------- | -------------------------------- |
| Video  | `POST /v1/video_generation`    | async   | create → poll → retrieve → CDN URL |
| Image  | `POST /v1/image_generation`    | sync    | image URL(s)                     |
| Speech | `POST /v1/t2a_v2`              | sync    | hex-encoded audio in JSON        |
| Music  | `POST /v1/music_generation`    | sync    | audio (hex or URL)               |

All share base URL `https://api.minimaxi.com` and `Authorization: Bearer <key>`.

### Two response patterns

- **Video is asynchronous**: submit, poll `/v1/query/video_generation` until `Success`,
  then `/v1/files/retrieve` for the download URL. Progress streamed to the browser via SSE.
- **Image / Speech / Music are synchronous**: one POST returns the result. Speech and
  music return **hex-encoded** audio bytes inside the JSON — the server decodes hex to
  binary and serves it as a playable file.

## Access & quota notes

- The key is a **Token Plan** key, so `music-3.0` / `music-2.6` / `music-cover` are usable
  (these are Token-Plan-gated; `-free` variants are RPM 3 for everyone).
- **Video is capped at 3 generations/day** — the UI must clearly flag this so a click
  doesn't burn scarce quota. Image/speech/music are RPM-limited, not daily-capped.

## Architecture

Single Go binary, stdlib only. The MiniMax key is supplied by the browser per request
via the `X-API-Key` header (entered in the top-right menu, held in memory for the session
only — never persisted). Requests without a key return 401.

- Shared `apiClient` + auth + base URL.
- One handler per modality: `/api/video` (SSE), `/api/image`, `/api/speech`, `/api/music`.
- Frontend: tabbed single page. Shared prompt box + model/option selectors; result pane
  swaps between `<video>`, `<img>`, and `<audio>` per tab.

## Image input (answers "改造现有图片")

MiniMax supports **image → video** (`first_frame_image`, any image as start frame) and
**image → image** (`subject_reference` with `type: character` — a single frontal portrait,
not arbitrary image editing), but has no video-to-video. The Video tab takes any first-frame
image; the Image tab takes a character reference. Images pass as public URL or Base64 Data URL.

## Build phases

1. **Relocate** current video tool into this repo + first commit. ✅
2. Refactor server into tabbed shell + shared API client. ✅
3. **Image** tab (simplest sync path). ✅
4. **Speech** tab (hex → binary decode). ✅
5. **Music** tab. ✅ (needs long client timeout — music takes ~2 min)
6. Image-input wiring: Video i2v + Image i2i. ✅

## Non-goals (v1)

- Language/chat models (MiniMax-M3) — different UX and streaming model.
- Video-to-video transformation — not offered by the API.
- Persistent history / user accounts — it's a single-key local playground.
