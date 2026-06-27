# Tests · M4 · Membership drives the ring

## Setup

- Start with 3 nodes, `rf=3`, short detection timeouts. Observed via `/api/nodes` and
  `/api/cluster/ring`.

## Cases

### 1. New node enters the ring  ← headline
- Start with A,B,C. Record `GET /api/nodes` (3 nodes) and ring snapshot vnode count (450).
- Start node D seeded to A. Within 5s, every node's `/api/nodes` shows 4 nodes and the ring
  snapshot has 600 vnodes (150×4).

### 2. Dead node leaves the ring
- Hard-kill D. Within the dead-timeout window, surviving nodes' `/api/nodes` drops back to 3 and
  the ring snapshot returns to 450 vnodes.

### 3. Cluster still serves keys after a death
- With D dead, `PUT /keys/k` `v` and `GET /keys/k` on A still succeed (`201`/`200`) — placement
  re-routed to live nodes.

### 4. Self present before convergence
- A node started alone (no reachable seeds) still lists itself in `/api/nodes` and serves a local
  `PUT`/`GET` round-trip.

### 5. Revived node re-enters
- Restart D; within 5s it reappears in every node's `/api/nodes`.

## Pass condition

Cases 1–4 pass; case 5 if revival is implemented.
