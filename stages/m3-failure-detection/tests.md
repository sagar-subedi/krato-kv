# Tests · M3 · Failure detection

## Setup

- 3-node cluster. The tester starts nodes with **short** detection timeouts via flags/env
  (e.g. `--gossip-suspect 2s --gossip-dead 4s`) so the test runs in seconds.
- Observed via `/api/debug/gossip`.

## Cases

### 1. Dead node is detected  ← headline
- All 3 alive and converged. Hard-kill node C.
- Within `suspect+grace`: A and B mark C `suspect`.
- Within `dead+grace`: A and B mark C `dead`.

### 2. Healthy nodes stay alive
- Throughout case 1, A and B never mark **each other** suspect/dead (no false positives among live
  nodes).

### 3. Revival restores alive
- Restart node C (same id, bumped generation). Within 5s, A and B show C `alive` again.

### 4. No self-suspicion
- A node never reports **itself** as anything but `alive`.

## Pass condition

Cases 1–4 pass. Case 2 (no false positives) is as important as detecting the real failure.
