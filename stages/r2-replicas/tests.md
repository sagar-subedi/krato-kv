# Tests · R2 · Replica sets

## Setup

- Probe (`ringprobe`) for the ring-level cases, extended with:
  - `replicas <key> <n>` → prints `{"key":..,"replicas":[id,...]}`
- 1 node on `<PORT>` for the HTTP case (it registers itself in the ring on boot).

## Cases

### 1. Replica set has N distinct nodes
- Ring `n1..n5`; `replicas alpha 3` → exactly 3 entries, all distinct.

### 2. Primary is the single owner
- For any key, `replicas key 3`'s first element equals `owner key` from R1.

### 3. Clamps to cluster size
- Ring `n1,n2`; `replicas key 3` → exactly 2 entries (not 3, no duplicates, no infinite loop).

### 4. Ordering is stable
- `replicas key 3` twice → identical ordered slices.

### 5. /api/cluster/ring shape
- `GET /api/cluster/ring` → `200`, JSON object; every value is a known node ID; the number of keys
  equals `vnodes × nodeCount` (150 for a single node).

## Pass condition

All 5 cases pass.
