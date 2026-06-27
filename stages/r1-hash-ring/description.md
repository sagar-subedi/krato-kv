# Stage R1 · The hash ring

> Extension: Consistent Hashing · difficulty: medium

To distribute data across many nodes you need a rule for *which node owns which key*. The naive
rule — `hash(key) % N` — is a disaster in a cluster: changing `N` (adding or removing one node)
remaps almost every key. **Consistent hashing** solves this: adding or removing a node only moves
the keys that node is responsible for. This is the technique behind Dynamo, Cassandra, and Riak.

## Background

Picture a ring of integers `0 … 2^64-1`. Each node is hashed onto several points on the ring. A
key is hashed onto the ring too; its owner is the **first node encountered walking clockwise** from
the key's position.

Hashing each node to a single point gives lumpy, unbalanced ownership. The fix is **virtual nodes
(vnodes)**: hash each physical node to many points (Krato uses **150**). With 150 evenly-scattered
points per node, ownership is statistically balanced, and a departing node's load is spread across
*all* survivors rather than dumped on one neighbor.

## Your task

Implement `HashRing` (use `github.com/cespare/xxhash/v2` for hashing):

```go
func NewHashRing(vNodes int) *HashRing
func (hr *HashRing) AddNode(node Node)       // adds vNodes points: hash("<id>#<i>")
func (hr *HashRing) RemoveNode(nodeID string)
func (hr *HashRing) GetNode(key string) (Node, bool)  // first node clockwise from hash(key)
func (hr *HashRing) GetAllNodes() []Node
```

where `type Node struct { ID, Address string }`.

- Keep a sorted `[]uint64` of vnode hashes plus a `map[uint64]nodeID`. After `AddNode`/`RemoveNode`,
  re-sort the slice.
- `GetNode` does a **binary search** (`sort.Search`) for the first vnode hash `>= hash(key)`,
  wrapping to index `0` if the key is past the last point.
- Guard all of it with a `sync.RWMutex`.

## Hints

- vnode key convention: `fmt.Sprintf("%s#%d", node.ID, i)` for `i` in `[0, vNodes)`.
- `sort.Search(len(ring), func(i int) bool { return ring[i] >= h })` returns the insertion point;
  `if idx == len(ring) { idx = 0 }` handles wraparound.
- Removing a node means dropping all its hashes from both the slice and the map, then re-sorting.

## How this maps to Krato

`internal/ring/ring.go` — `HashRing`, `Node`, `NewHashRing`, `AddNode`, `RemoveNode`, `GetNode`,
`hashKey`. Reproduced directly.

## Tests

Since the ring is internal, the tester exercises it through behavior in later stages and through a
**unit-test harness**: the tester compiles a tiny probe (`cmd/ringprobe`, provided) that imports
your ring and prints ownership, then asserts balance and stability properties. See
[`tests.md`](./tests.md).
