# Tests · R1 · The hash ring

## Setup

The ring has no network surface yet, so the tester uses a **probe**: a tiny `main` (provided at
`course/tester/probes/ringprobe`) that imports the attempt's `ring` package, builds a ring, and
prints JSON to stdout. The tester copies it into the attempt module, runs it, and parses the JSON.

Probe commands used:
- `add <id>...` then `owner <key>` → prints `{"key":..,"owner":..}`
- `distribution <n-keys>` → prints `{"<nodeID>": <count>, ...}`
- `add`/`remove` then `remap <n-keys>` → prints fraction of keys whose owner changed

## Cases

### 1. Deterministic ownership
- Build ring with nodes `n1,n2,n3`. `owner "alpha"` twice → identical owner both times.

### 2. Balance (vnodes work)  ← headline
- Ring of `n1..n5`, `distribution 10000`.
- **then** each node owns between **12%** and **28%** of keys (a single-point ring would be wildly
  skewed; 150 vnodes keeps every node near 20%).

### 3. Minimal remap on add
- Ring of `n1..n4`; record owners of 10000 keys. Add `n5`; `remap 10000`.
- **then** the fraction of keys that changed owner is `<= 0.35` (≈ 1/5 expected; modulo hashing
  would move ~80%).

### 4. Minimal remap on remove
- Ring of `n1..n5`; remove `n3`; `remap 10000`.
- **then** changed fraction `<= 0.35`, and **no** key that did not previously belong to `n3` moved
  (keys only migrate off the removed node).

### 5. Empty ring
- `owner "x"` on an empty ring → probe prints `{"found":false}`; `GetNode` returns `(_, false)`.

## Pass condition

All 5 cases pass. Cases 3–4 are the whole point of consistent hashing.
