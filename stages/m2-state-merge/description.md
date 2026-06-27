# Stage M2 · State propagation

> Extension: Cluster Membership (Gossip) · difficulty: hard

Joining tells a new node about the cluster *once*. To keep everyone's view current as the cluster
changes, nodes must **continuously gossip and merge** state. The tricky part is conflict
resolution: two nodes may hold different beliefs about a third node. Krato settles these with
per-member **generation numbers**.

## Background

Every ~500ms each node picks a few random alive peers and sends them its member table. A receiver
**merges** incoming members into its own table. The merge rule for each member:

- Higher `Generation` always wins (it's a deliberate, newer assertion about that member — e.g. a
  node that restarted and bumped its own generation).
- Same generation: a "worse" state can be adopted (`alive → suspect → dead`) but you don't revive a
  `dead` node without a higher generation. `LastSeen` is taken as the max.

Generations are how a recovered node re-asserts liveness: when it comes back (or is un-isolated by
chaos), it bumps its own generation so its `alive` overrides everyone's stale `dead` belief.

## Your task

1. A `gossipLoop()` on a ~500ms ticker that sends your full member table to N random **alive** peers
   (N≈3).
2. A `merge(senderID, remote map[string]Member)` implementing the generation rule above.
3. Bump `self`'s generation on (re)start so the cluster trusts your liveness.
4. A `SetEnabled(bool)` that pauses/resumes gossip (used by chaos in the observability extension);
   resuming bumps generation.

## Hints

- Pick random peers by shuffling the alive set; skip self.
- "Don't revive a dead node at equal generation" prevents flapping when a genuinely dead node's old
  `alive` records are still floating around the network.
- Keep the merge pure and well-tested — it is the heart of the protocol and the easiest place to
  introduce subtle convergence bugs.

## How this maps to Krato

`internal/gossip/gossip.go` — `gossip()`, `gossipLoop()`, `merge()`, `SetEnabled()`. Reproduced
directly.

## Tests

See [`tests.md`](./tests.md): a fact injected at one node reaches all nodes (convergence), and a
higher generation overrides a lower one.
