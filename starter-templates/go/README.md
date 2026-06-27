# Krato — your attempt

This is your starting point for **Build Your Own Distributed Key-Value Store**. It compiles and
boots a bare HTTP node (enough to begin Stage B1). You grow it, stage by stage, into the full
Krato.

## Layout

```
cmd/node/main.go   # the node entrypoint (you extend this; later, internal/node/app.go)
your_program.sh    # how the tester builds + runs your node — keep it working
cli_program.sh     # how the tester builds + runs your CLI (needed from B6)
go.mod             # add deps per-stage (see comments inside)
```

## Workflow

1. Read the current stage in `course/stages/<slug>/description.md`.
2. Implement it.
3. Run the tests: `make -C course test STAGE=<slug>` — or click **Run tests** in the dashboard
   (`make -C course dashboard`).
4. A pass unlocks the next stage.

## Suggested package layout (you create these as stages introduce them)

```
internal/store/        # B3–B5, Q1: BoltStore, WAL, Engine, vector clocks
internal/config/       # B6
internal/ring/         # R1–R2
internal/rpc/          # G1–G2 (+ proto/)
internal/coordinator/  # Q2–Q6
internal/gossip/       # M1–M4
internal/replication/  # A1
internal/observe/      # O1–O2
internal/api/          # O1–O5 (HTTP routes; some land earlier)
internal/node/         # G2+ composition root
cmd/cli/               # B6
web/                   # D1 (provided starter)
```

You don't have to match these names, but the `tests.md` solution pointers reference them.
