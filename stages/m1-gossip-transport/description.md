# Stage M1 · Gossip transport + join

> Extension: Cluster Membership (Gossip) · difficulty: medium

So far membership has been a static `--seeds` list. Real clusters need nodes to **discover each
other and notice failures automatically**, with no central coordinator to become a bottleneck or a
single point of failure. Krato uses a **SWIM-style gossip protocol** over UDP. This stage builds
the transport and the join handshake; the next stages add propagation and failure detection.

## Background

Gossip is "epidemic" communication: each node periodically tells a few random peers what it knows,
and information spreads exponentially. SWIM (Scalable Weakly-consistent Infection-style Membership)
is the canonical design. Krato uses UDP because gossip is small, frequent, and tolerant of loss —
TCP's reliability and connection overhead would be wasteful.

A `Member` records what one node knows about another:
```go
type Member struct {
    ID          string
    GossipAddr  string     // UDP address
    GrpcAddress string     // how to reach it for data RPCs
    State       NodeState  // alive | suspect | dead | left
    Generation  int64      // bumped to override stale gossip about this member
    LastSeen    time.Time
}
```

## Your task

1. Open a UDP socket on the `--gossip` port and start a `listen()` loop that decodes incoming
   `Message`s (JSON is fine).
2. Define a `Message{Type, SenderID, Members map[string]Member, ...}`.
3. Implement **join**: on startup, send a `HELLO`/sync message to each seed; on receiving one,
   reply with your full member table so the newcomer learns the cluster.
4. Maintain a `members map[string]*Member` guarded by a mutex; add `self` as `alive`.
5. Expose `GetMembers() []Member` (alive only) and `GetFullState() map[string]Member`, and serve
   `GET /api/debug/gossip` with the full state (for tests).

## Hints

- `net.ListenUDP("udp", addr)` for the socket; `ReadFromUDP` in the listen loop.
- Keep messages small; a 64KB UDP datagram is plenty for a teaching cluster.
- The newcomer must advertise its `GrpcAddress` so peers can later route data RPCs to it.

## How this maps to Krato

`internal/gossip/gossip.go` — `Gossiper`, `Member`, `Message`, `NewGossiper`, `Start`, `join`,
`listen`, `GetMembers`, `GetFullState`; and `internal/api/server.go` `handleDebugGossip`.

## Tests

See [`tests.md`](./tests.md): a node started with a seed learns about the seed (and vice versa)
within a couple seconds.
