# Tests · G2 · Peer client + composition root

## Setup

- **2 nodes**, each with distinct `--id`, `--http`, `--grpc`, and pointed at each other via
  `--seeds` (gRPC addresses). The tester gives them ~2s to wire up.

## Cases

### 1. Both nodes know the full membership
- `GET /api/nodes` on node A → JSON `nodes[]` contains **both** node IDs.
- Same on node B.

### 2. Peer client connects (Ping)
- The tester exposes/asserts via a debug route or log that node A successfully `Ping`ed node B
  (response node_id = B's id). (If no debug route, assert both appear "alive"/connected in
  `/api/nodes`.)

### 3. Composition root lifecycle
- Send `SIGTERM` to a node → exits `0` within 6s (App.Shutdown closes engine + both servers
  cleanly, no panic in logs).

### 4. Self is a ring member
- A single node started with no seeds still appears in its own `GET /api/nodes`.

### 5. Engine still serves locally
- `PUT /keys/x` body `v` on node A → `201`; `GET /keys/x` on node A → `200` `v`.
  (Cross-node replication is the *next* extension; here we only require local correctness +
  membership wiring.)

## Pass condition

Cases 1, 3, 4, 5 pass; case 2 best-effort if a debug surface exists.
