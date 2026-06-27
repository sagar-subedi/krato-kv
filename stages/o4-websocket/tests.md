# Tests · O4 · WebSocket event stream

## Setup

- 1 node on `<PORT>`. The tester is a WebSocket client (gorilla/websocket).

## Cases

### 1. Live event delivery  ← headline
- Connect to `ws://127.0.0.1:<PORT>/ws`.
- In parallel, `PUT /keys/k` body `v` over HTTP.
- Within 2s the WS client receives a JSON message with `type == "key_op"` and
  `metadata.key == "k"`.

### 2. Multiple subscribers both receive
- Two WS clients connected; one HTTP write → both receive the event (fan-out works).

### 3. Keepalive ping
- Hold a connection idle; within ~35s the client's ping handler fires (a control ping frame is
  received). (Tester uses a shortened assertion window if the ping interval is configurable;
  otherwise this is a longer-running optional check.)

### 4. Clean unsubscribe on disconnect
- Open and close 20 WS connections; the server does not leak (a subsequent write still delivers to a
  fresh subscriber, and no goroutine-count blowup is observable via `/metrics` if exposed).

## Pass condition

Cases 1, 2 pass; 3, 4 best-effort/longer-running.
