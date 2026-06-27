# Tests · H1 · Snapshot + WAL compaction

## Setup

- 1 node, fresh db + wal, with a **small** compaction threshold via `--wal-compact-bytes 65536`
  (or a short `--wal-compact-interval`).

## Cases

### 1. WAL shrinks after compaction  ← headline
- Write enough keys to exceed the threshold (tester watches the wal file size grow past it).
- After the compaction trigger fires, the wal file size drops substantially (below the threshold).

### 2. No data lost across compaction + restart
- After compaction, hard-kill the node, restart with the same db+wal.
- All previously-written keys still `GET` `200` with correct values.

### 3. Writes after compaction recover too
- Compact, then write `kN=vN`, hard-kill, restart → `kN` recovers (the new segment replays).

### 4. Crash-during-write safety
- Hard-kill the process while writing rapidly around a compaction; on restart every **acknowledged**
  write is present (no record lost in the rotation window).

## Pass condition

Cases 1, 2, 3 pass; case 4 is the stress assertion.
