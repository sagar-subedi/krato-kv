# Build Your Own Distributed Key-Value Store

A CodeCrafters-style, stage-by-stage course. Follow every stage in order and you will have
built **Krato** — a 5-node distributed key-value store with consistent hashing, gossip
membership, quorum replication, vector clocks, TTL, chaos engineering, and a real-time
observability dashboard.

This directory is self-contained course infrastructure. It does **not** modify the Krato
application itself — the finished `internal/`, `cmd/`, and `web/` code in the repository root
serves as the reference "solution" you are working toward.

---

## How the course is structured

- **`course-definition.yaml`** — the manifest: 6 base stages + 8 extensions, ~28 stages total.
- **`stages/<NN-slug>/`** — one folder per stage, each with:
  - `description.md` — the concept, **Your Task**, hints, and how it maps to the real repo.
  - `tests.md` — the exact, machine-checkable contract the tester enforces.
- **`starter-templates/go/`** — the skeleton repo you start from.
- **`tester/`** — the Go test runner. It compiles your program via `your_program.sh`, boots one
  or more node processes, drives them as a black-box client over HTTP/gRPC, and asserts.
- **`dashboard/`** — a local web UI (served by `dashboard/server.go`) that shows your progress,
  runs tests, and unlocks the next stage on a pass.
- **`solutions/go/`** — pointers from each stage to the repo files that realize it.

### The golden rule: API-first

Stage 1 (`b1-boot-server`) stands up the HTTP server, and stage 2 defines the stable
`/keys/{key}` + `/api/keys` contract. **Every later stage fills in behind that boundary.**
The tester always drives your node(s) over this HTTP interface (and only inspects gRPC where a
stage is explicitly about gRPC), so your internal design can evolve freely between stages.

---

## Getting started

```bash
# 1. Copy the starter into a working directory and initialize git
cp -r course/starter-templates/go ~/krato-attempt && cd ~/krato-attempt
git init && git add -A && git commit -m "init"

# 2. Open the progress dashboard (from the krato repo root)
#    First run builds the React UI (npm install + vite build), then serves it.
make -C course dashboard          # serves http://localhost:7777

# 3. Implement the current stage, then run its tests
make -C course test STAGE=b1-boot-server
#   …or just click "Run tests" in the dashboard.
```

A passing run records the stage in `.krato-course/progress.json` and unlocks the next stage
automatically. The dashboard reflects CLI runs on refresh.

> Set `KRATO_ATTEMPT=/path/to/your/working/copy` so the tester knows which directory to build.
> It defaults to the repo root (which is the finished "golden" solution — useful for verifying
> the test specs themselves).

---

## Prerequisites

- Go 1.25+
- Node 22+ (for the progress dashboard UI, and for the optional `dashboard` *extension*)
- `protoc` + `protoc-gen-go` / `protoc-gen-go-grpc` (only needed from the `inter-node-rpc`
  extension onward)

---

## Verifying the course itself (for authors)

The tester is plain Go (stdlib-only). The progress dashboard is a React/Vite app (`dashboard/web`)
served as a static bundle by `dashboard/server.go`. To sanity-check everything against the finished
Krato (the "golden" solution):

```bash
make -C course lint-definition     # manifest ↔ stage tree ↔ extensions are consistent
( cd course && go vet ./... )      # Go tooling compiles
( cd course/dashboard/web && npm install && npm run build )   # UI type-checks + bundles
make -C course verify              # runs the implemented testers against the repo root
```

`make -C course verify` builds `./cmd/node` from the repo and drives it: the representative testers
(`b1`, `b2`, `b3`, `q2`, `m1`) should pass, proving their `tests.md` contracts are satisfiable by
real code. Requires Go 1.25+ and a Unix-like shell (Linux/macOS/WSL).

## Tester scope

The instructional content (`description.md`) and the test contract (`tests.md`) are written for
**every** stage. The tester *program* ships with a reusable harness plus a representative
implemented test case per extension; the `tests.md` specs make the remaining cases mechanical to
add. See `tester/README.md`.
