# Tests · D2 · AI diagnostics (Bonus)

## Setup

- 1 node on `<PORT>`. Two modes:
  - **unconfigured**: started **without** `KRATO_GEMINI_API_KEY`.
  - **configured**: started with a valid key (only run when the tester is given one via
    `KRATO_GEMINI_API_KEY`; otherwise these cases are skipped, not failed).

## Cases

### 1. Graceful degradation when unconfigured  ← headline
- `POST /api/ai/chat` `{"message":"hi"}` with no key configured → `503` (engine not configured), and
  the node otherwise serves all KV traffic normally.

### 2. Wrong method rejected
- `GET /api/ai/chat` → `405`.

### 3. SSE shape (configured)
- `POST /api/ai/chat` `{"message":"How many nodes are in the cluster?"}` →
  `Content-Type: text/event-stream`; the response is one or more `data: ...\n\n` chunks; the stream
  ends cleanly.

### 4. Tool call round-trip (configured, best-effort)
- `set_key` a value via a prompt, then ask the assistant to read it back; assert the streamed text
  contains the value. (Non-deterministic; treated as best-effort due to model variance / rate
  limits.)

## Pass condition

Cases 1, 2 pass always. Cases 3, 4 pass only when a key is provided; otherwise reported as
**skipped**.
