# Krato course tester

A dependency-free (stdlib-only) Go program that builds and drives a learner's node(s) as a black
box and reports a structured pass/fail per stage.

## Environment

Like CodeCrafters' own testers, this runner expects a **Unix-like shell** to invoke
`your_program.sh` (Linux, macOS, or WSL/Git-Bash on Windows). It uses `bash` to run the script and
process signals for graceful-shutdown checks. Running the full suite under native Windows `cmd`/
PowerShell is not supported; use WSL.

## Run

```bash
# one stage (writes .krato-course/progress.json, unlocks the next on a pass)
KRATO_ATTEMPT=/path/to/attempt go run . --stage b1-boot-server --json=false

# every implemented stage tester, against the golden repo (verification)
go run . --all

# validate the manifest / stage tree
go run . --lint-definition ../course-definition.yaml
```

`KRATO_ATTEMPT` selects the working copy to test; it defaults to the repo root, which is the
finished "golden" solution — useful for proving the test specs are satisfiable.

## How it drives the node

- Builds + launches the attempt via its `your_program.sh`, forwarding
  `--id --http --grpc --gossip --db --wal [--seeds] [stage flags]`.
- Asserts purely over **HTTP** (and WebSocket where a stage needs it). It deliberately avoids a
  gRPC client so the tester stays stdlib-only: to observe replication it uses the server-side
  fan-out endpoint `/api/cluster/keys`, and to observe membership it uses `/api/debug/gossip`.
- Captures each node's stdout/stderr and attaches it to failing results.

### Seed convention

`--seeds` values are **gossip addresses** (`host:gossipPort`), matching the golden repo. Multi-node
testers wait for membership to converge via `/api/nodes` rather than assuming an instant cluster, so
they work whether membership comes from static wiring (early stages) or gossip (later stages).

## Output contract

```json
{
  "stage": "b1-boot-server",
  "passed": true,
  "assertions": [{"name":"binds-port","passed":true,"detail":""}],
  "logs": "…captured node output…"
}
```

The dashboard's **Run tests** button shells out to `go run . --stage <slug> --json` and renders this.

## Implemented vs specified

Implemented representative testers (validated against the golden repo): `b1-boot-server`,
`b2-get-set-mem`, `b3-bbolt`, `q2-coord-write`, `m1-gossip-transport` — one across the base track,
one for replication, one for gossip.

Every other stage's machine-checkable contract is fully written in `course/stages/<slug>/tests.md`.
To implement one, add a `func testXX(attempt string) coursekit.Result` to `cases.go` and register
it in the `registry` map — follow the existing examples. Unimplemented stages report `SKIP` with a
pointer to their spec.

## Probes

Some stages test internal packages that have no network surface (the hash ring, vector clocks). For
those, a **probe** under `probes/*.go.tmpl` is copied into the attempt module at test time, built,
and run; it prints JSON the tester parses. They are stored as `.go.tmpl` so the course module
doesn't try to compile code that imports the attempt's packages.
