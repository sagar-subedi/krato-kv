# Tests · B6 · Config + CLI client

## Setup

- The tester builds **both** binaries via `your_program.sh` (node) and a `cli_program.sh` (or a
  documented `go build ./cmd/cli`).
- A node is started for the CLI round-trip on `<PORT>`.

## Cases

### 1. Flag beats env beats default (port)
- Start node with `KRATO_HTTP=<P1>` in env **and** `--http <P2>` flag.
- **then** the server is reachable on `<P2>`, not `<P1>` (flag wins).

### 2. Env honored when no flag
- Start node with only `KRATO_HTTP=<P1>` (no `--http`).
- **then** reachable on `<P1>`.

### 3. YAML file honored
- Write `krato.yaml` with `http: "<P3>"` in the node's working dir; start with no flag/env for
  http.
- **then** reachable on `<P3>`.

### 4. seeds csv parses to slice
- Start with `--seeds "a:7070, b:7070 ,, c:7070"`; the node logs or exposes 3 seeds (empty entries
  trimmed). (Checked via a debug log line `seeds=3` or `/api/debug/...` if available; otherwise
  asserted indirectly in the gossip extension.)

### 5. CLI set/get/delete round-trip
- `krato-cli --api http://127.0.0.1:<PORT> set k v` → prints `OK`.
- `krato-cli --api ... get k` → prints `v`.
- `krato-cli --api ... delete k` → prints `OK`.
- `krato-cli --api ... get k` → prints `Error: key not found`.

### 6. CLI --ttl
- `krato-cli set k2 v2 --ttl 1s` → `OK`.
- Wait `1.5s`, `krato-cli get k2` → `Error: key not found`.

## Pass condition

Cases 1–3, 5, 6 pass. Case 4 is best-effort at this stage (fully exercised in
`cluster-membership`).
