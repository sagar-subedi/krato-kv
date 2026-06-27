# Tests · M1 · Gossip transport + join

## Setup

- Nodes are started with `--gossip <UDP_PORT>` and `--seeds <other-gossip-addrs>`.
- Membership is observed via `GET /api/debug/gossip` (full state map keyed by node id).

## Cases

### 1. Two nodes find each other  ← headline
- Start node A (no seeds), then node B with `--seeds <A-gossip-addr>`.
- Within 3s: `GET /api/debug/gossip` on **A** contains B; on **B** contains A. Both as `alive`.

### 2. Newcomer learns the whole cluster
- Start A, B (seeded to A), then C seeded only to A.
- Within 5s, C's `/api/debug/gossip` lists **A and B** (it learned B transitively via A's reply).

### 3. Self is always present and alive
- Each node's debug state includes itself with `state == "alive"` and a non-empty `GrpcAddress`.

### 4. GrpcAddress advertised
- B's record of A contains A's gRPC address (so data RPCs are routable). Non-empty and parses as
  host:port.

## Pass condition

Cases 1–4 pass.
