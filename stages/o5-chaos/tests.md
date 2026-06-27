# Tests · O5 · Chaos injection

## Setup

- 3-node cluster, `rf=3`, short gossip detection timeouts.

## Cases

### 1. Get/set chaos status
- `GET /api/chaos` → `200` `{latency:0, killed:false}` initially.
- `POST /api/chaos` `{"latency":"0s","killed":true}` → `200`; `GET /api/chaos` → `killed:true`.

### 2. Killed node fails its own ops
- With node A killed, an op routed through A's coordinator path returns an error/`503` (it behaves
  as down).

### 3. Latency injection delays responses  ← headline
- `POST /api/chaos` `{"latency":"300ms","killed":false}` on node A.
- A coordinator op on A now takes `>= 300ms` (assert measured latency), while an un-chaosed node B
  is fast.

### 4. Killed node is detected dead by peers
- Kill A via chaos (which pauses its gossip). Within the dead-timeout window, B and C mark A `dead`
  in `/api/debug/gossip`, and `/api/nodes` on B drops A.

### 5. Un-kill restores the node
- `POST /api/chaos` `{"killed":false}` on A; within 5s peers show A `alive` again (generation
  bumped).

## Pass condition

Cases 1, 2, 3 pass; 4, 5 pass when chaos is wired to `gossip.SetEnabled`.
