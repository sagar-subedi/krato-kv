# Stage M4 · Membership drives the ring

> Extension: Cluster Membership (Gossip) · difficulty: medium

Gossip now knows who is alive, but the **hash ring** — which decides where data lives — is still
the static thing you built in the RPC extension. This stage connects them: a node joining makes it
a replica target; a node dying takes it out of rotation. Data placement now tracks live membership
automatically, which is what makes the cluster self-healing.

## Background

The gossiper is the source of truth for membership; the ring is a derived view. You wire them with
a channel: the gossiper emits `MemberEvent{Member, IsJoin, IsDead}` whenever a node's
liveness changes, and the composition root consumes these to call `ring.AddNode` / `ring.RemoveNode`
and to open/close gRPC client connections.

This is also where chaos-mode failover becomes visible: when a node is marked dead, the keys it
owned are re-assigned to the next nodes clockwise, and the dashboard can animate the redistribution.

## Your task

1. Give the gossiper a `ringCh chan MemberEvent` (or a callback). Emit on it when a member becomes
   `alive` (join) or `dead`.
2. In `internal/node/app.go`, run a goroutine that consumes `ringCh`:
   - join → `ring.AddNode(Node{ID, Address: grpcAddr})` and `coordinator.ConnectPeer`.
   - dead → `ring.RemoveNode(id)`.
3. Publish a membership event onto the event bus too (so the UI / `/api/events/history` sees it).
4. Replace the static `--seeds`-into-ring wiring from G2: the ring is now populated purely by
   gossip (seeds are only the *bootstrap contact*, not the membership source).

## Hints

- Add *self* to the ring at startup before gossip converges, so a lone node still serves its own
  keys.
- Debounce/idempotency: `AddNode` for a node already present should be harmless (re-adding the same
  vnodes is fine if you remove-then-add or guard it).
- A dead node returning (alive again) must re-enter the ring — handle the `dead → alive` edge.

## How this maps to Krato

`internal/gossip/gossip.go` (`MemberEvent`, `notifyRing`) and `internal/node/app.go` (the goroutine
draining `ringCh` into `ring.AddNode/RemoveNode` + `ConnectPeer`). Reproduced directly.

## Tests

See [`tests.md`](./tests.md): adding a node changes `/api/cluster/ring` and `/api/nodes`; killing a
node removes it and the cluster keeps serving its keys.
