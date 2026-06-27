# Stage O1 · Event bus

> Extension: Observability & API · difficulty: easy

A distributed system you can't see inside is impossible to debug or teach. The observability
extension builds that visibility, starting with an **event bus**: an in-process pub/sub hub that
every interesting operation publishes to, and that the dashboard subscribes to. This is the
backbone of Krato's real-time UI.

## Background

The event bus is a fan-out: publishers (the coordinator, the gossiper) emit `Event`s; subscribers
(WebSocket connections) each get their own buffered channel. A bounded **history ring buffer**
keeps the last N events so a dashboard that connects late can backfill recent activity.

```go
type Event struct {
    Type      EventType   // gossip | replication | key_op | node_status | cluster_health
    NodeID    string
    Timestamp time.Time
    Metadata  interface{}
}
```

## Your task

1. Build `EventBus`:
   - `NewEventBus(maxHistory int)`.
   - `Subscribe() chan Event` / `Unsubscribe(ch)`.
   - `Publish(nodeID, type, metadata)` and `PublishEvent(Event)` — deliver to all subscribers
     (non-blocking: drop or skip a full subscriber rather than stalling the publisher) and append to
     history.
   - `GetHistory() []Event`.
2. Publish a `key_op` event from the coordinator's `Write`/`Read`/`Delete` with metadata
   `{op, key, key_hash, replica_nodes, consistency, nodes, success}`.
3. Serve `GET /api/events/history` → JSON array of the buffered events.

## Hints

- Use buffered subscriber channels (e.g. cap 64) and a `select { case ch <- e: default: }` so one
  slow WebSocket client can't block the whole bus.
- Guard subscribers + history with a mutex; copy the history slice on `GetHistory`.
- Keep `maxHistory` bounded (Krato uses 500–1000) — it's a ring buffer, not a log.

## How this maps to Krato

`internal/observe/events.go` (`EventBus`, `Event`, `EventType`) and the `c.events.Publish(...)`
calls in `internal/coordinator/coordinator.go`; `internal/api/server.go` `handleEventHistory`.

## Tests

See [`tests.md`](./tests.md): a write produces a `key_op` event retrievable from
`/api/events/history`.
