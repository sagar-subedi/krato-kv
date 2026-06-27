# Stage O4 · WebSocket event stream

> Extension: Observability & API · difficulty: medium

`/api/events/history` is a snapshot; the dashboard wants a *live* feed. This stage pushes events to
browsers in real time over a WebSocket, with the keepalive and reconnect discipline needed to
survive proxies and flaky networks.

## Background

A WebSocket subscriber gets its own event-bus channel; the server forwards each event as JSON.
Long-lived connections die silently behind load balancers and proxies (Cloudflare closes idle
connections after ~100s), so the server sends periodic **ping frames** and the client reconnects
with exponential backoff. Krato's reconnect contract is part of why the dashboard stays live in
production.

## Your task

1. `GET /ws`: upgrade the connection (gorilla/websocket), `Subscribe()` to the event bus, and:
   - **Write loop**: forward each `Event` as JSON; every 30s send a `PingMessage` keepalive.
   - **Read loop**: read (and discard) client messages purely to detect disconnect; on read error,
     tear down and `Unsubscribe`.
2. Guard concurrent writes to the socket with a mutex (the ticker and the event forward both write).
3. Document the client reconnect contract: backoff `1s → 2s → 4s → … → max 15s`, and a client-side
   `{"type":"ping"}` every 30s.

## Hints

- Use a `CheckOrigin` that returns true (single-origin app) — otherwise browsers are rejected.
- Always `Unsubscribe` on exit, or you leak channels for every dropped connection.
- The read loop is mandatory even though you ignore the payload — without it you won't notice a
  half-open connection.

## How this maps to Krato

`internal/api/server.go` — `handleWS` (the upgrader, subscribe, dual read/write loops, 30s ping).
The client side lives in `web/src/App.tsx` (auto-reconnect). Reproduced directly.

## Tests

See [`tests.md`](./tests.md): a WebSocket client receives an event produced by a concurrent HTTP
write.
