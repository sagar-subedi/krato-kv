# Tests · M2 · State propagation

## Setup

- 3-node cluster (A seed; B, C seeded to A). Observed via `/api/debug/gossip`.

## Cases

### 1. Convergence  ← headline
- Start all 3. Within 5s, **every** node's debug state lists all 3 members as `alive`.

### 2. Continuous gossip keeps LastSeen fresh
- Over a 3s window, each node's `LastSeen` for its peers advances (gossip is ongoing, not one-shot).
  Assert two snapshots 2s apart show increasing `LastSeen`.

### 3. Higher generation wins
- Restart node C (it bumps its generation and rejoins). Within 5s, A and B show C as `alive` with a
  **higher** `Generation` than before the restart (the restart's assertion overrode any stale
  record).

### 4. Transitive propagation
- A fact only A and C could exchange directly (B never directly contacts C in the window) still
  reaches B — asserted by all three converging on identical membership.

## Pass condition

Cases 1–3 pass.
