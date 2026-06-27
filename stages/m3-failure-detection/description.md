# Stage M3 · Failure detection

> Extension: Cluster Membership (Gossip) · difficulty: hard

A cluster that never notices a dead node will keep routing data to a black hole. Failure detection
is the mechanism that moves a silent node through `alive → suspect → dead` so the rest of the
cluster can route around it. The hard part is doing this *without* false positives that flap a
healthy-but-slow node in and out.

## Background

SWIM separates **suspicion** from **death** to avoid premature eviction:
- If you haven't heard from a member within a *suspect timeout*, mark it `suspect`. This is a
  hypothesis, gossiped to others.
- If it stays silent past a longer *dead timeout*, mark it `dead`.
- Any fresh contact (a gossip message, or a higher generation) instantly restores it to `alive`.

Two timeouts (rather than one) give a slow node a grace window to prove it's alive before it's
evicted, which dramatically reduces flapping.

## Your task

1. A `failureDetectionLoop()` on a ~1s ticker that, for each non-self member, compares
   `time.Since(LastSeen)` against thresholds:
   - `> suspectTimeout` (e.g. 10s) and currently `alive` → `suspect`.
   - `> deadTimeout` (e.g. 30s) → `dead`.
2. Any received gossip referencing a member updates its `LastSeen` and (if it was suspect/dead at a
   lower generation) can restore `alive`.
3. Emit a membership event when a node transitions to `dead` or back to `alive` (consumed by the
   ring in M4 and the event bus later).

## Hints

- Reset `LastSeen` to `now` whenever you receive *any* message naming that member.
- Don't mark *self* as anything but alive.
- Keep timeouts configurable; the tester uses short ones to keep test runs fast.

## How this maps to Krato

`internal/gossip/gossip.go` — `detectFailures()`, `failureDetectionLoop()`, and the state
transitions inside `merge()`. Reproduced directly (the real thresholds are 10s/30s).

## Tests

See [`tests.md`](./tests.md): kill a node and watch its peers mark it `suspect` then `dead`; revive
it and watch it return to `alive`.
