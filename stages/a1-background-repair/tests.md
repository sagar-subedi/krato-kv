# Tests · A1 · Background repair loop

## Setup

- 3-node cluster, `rf=3`, short anti-entropy interval via `--antientropy-interval 1s`.

## Cases

### 1. Divergent replica converges without a read  ← headline
- `PUT /keys/k` `v2` on A (replicates).
- Directly gRPC-`Set` a stale `v0` (clock `{A:1}`) onto node C, **and never issue a coordinator
  read of `k`** (so read-repair can't be credited).
- Within `~3` anti-entropy intervals, node C's direct gRPC `Get{key:"k"}` → `value="v2"`.

### 2. Missing key is back-filled
- gRPC-`Delete` `k` on node C only. Without any read of `k`, within ~3 intervals C's direct
  `Get` → `found=true` `v2`.

### 3. Repair is idempotent / no clobber
- A replica already holding the newest version is not downgraded by the loop (clock unchanged across
  several intervals).

### 4. Stop is clean
- `SIGTERM` while the loop is running → process exits `0`, no goroutine-leak panics in logs.

## Pass condition

Cases 1, 2, 4 pass. Case 1 is the headline (convergence with **no** client read involved).
