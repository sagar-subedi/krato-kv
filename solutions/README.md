# Reference solution map

The finished Krato in the repository root **is** the reference solution. This table maps each stage
to the files that realize it, so an author (or a stuck learner) can compare. Each stage's
`description.md` also has a "How this maps to Krato" section with the same pointers in prose.

Three stages teach designs that go **beyond** today's repo (marked ⚡); for those, the pointer is
the closest existing code plus the documented delta.

| Stage | Reference files |
|---|---|
| `b1-boot-server` | `cmd/node/main.go`, `internal/node/app.go` (`Start`/`Shutdown`) |
| `b2-get-set-mem` | `internal/api/server.go` (`handleKeys`, `handleAPIKeys`) |
| `b3-bbolt` | `internal/store/store.go` (`Store`, `BoltStore`) |
| `b4-ttl` ⚡ | `internal/store/store.go` (`SetWithTTL`, `Sweep`), `engine.go` (`sweeperLoop`) + new `X-TTL` plumbing in `handlePut` |
| `b5-wal` | `internal/store/wal.go`, `internal/store/engine.go` (`NewEngine` replay) |
| `b6-config-cli` ⚡ | `internal/config/config.go`, `cmd/cli/main.go` + new `--ttl` flag / `X-TTL` header |
| `r1-hash-ring` | `internal/ring/ring.go` (`HashRing`, `AddNode`, `GetNode`) |
| `r2-replicas` | `internal/ring/ring.go` (`GetNodes`, `GetSnapshot`, `GetKeyInfo`), `api/server.go` `handleGetRing` |
| `g1-proto-server` | `proto/node.proto`, `internal/rpc/server.go`, generated `node*.pb.go` |
| `g2-client-peers` | `internal/rpc/client.go`, `internal/node/app.go`, coordinator `ConnectPeer`/`getClient` |
| `q1-vector-clocks` | `internal/store/vclock.go`, `internal/store/engine.go` (`SetVersioned`) |
| `q2-coord-write` | `internal/coordinator/coordinator.go` (`Write`, `quorumSize`) |
| `q3-coord-read` | `internal/coordinator/coordinator.go` (`Read`, `readResult`) |
| `q4-read-repair` | `internal/coordinator/coordinator.go` (read-repair loop in `Read`) |
| `q5-delete-tombstones` ⚡ | `internal/coordinator/coordinator.go` (`Delete`) + new tombstone fields in `vclock.go` & GC (today's repo hard-deletes) |
| `q6-consistency-levels` | `coordinator.go` (`quorumSize`, async branches), `api/server.go` (`X-Consistency`) |
| `m1-gossip-transport` | `internal/gossip/gossip.go` (`Gossiper`, `Member`, `join`, `listen`) |
| `m2-state-merge` | `internal/gossip/gossip.go` (`gossip`, `gossipLoop`, `merge`, `SetEnabled`) |
| `m3-failure-detection` | `internal/gossip/gossip.go` (`detectFailures`, `failureDetectionLoop`) |
| `m4-dynamic-ring` | `internal/gossip/gossip.go` (`MemberEvent`, `notifyRing`), `internal/node/app.go` (ringCh drain) |
| `a1-background-repair` | `internal/replication/antientropy.go`, `coordinator.go` (`RepairKey`) |
| `o1-event-bus` | `internal/observe/events.go`, coordinator `events.Publish` calls, `api` `handleEventHistory` |
| `o2-metrics` | `internal/observe/metrics.go`, `api/server.go` (`opsTotal`, `/metrics`) |
| `o3-json-api` | `api/server.go` (`handleGetNodes`, `handleGetClusterKeys`, `handleNodeDetails`), coordinator `ListClusterKeys`/`GetNodeDetails` |
| `o4-websocket` | `api/server.go` (`handleWS`), `web/src/App.tsx` (reconnect) |
| `o5-chaos` | `coordinator.go` (`ChaosStatus`, `SetChaos`, `applyChaos`), `api` `handleChaos` |
| `h1-wal-compaction` ⚡ | extends `internal/store/wal.go` & `engine.go` (net-new; repo's WAL only appends) |
| `h2-tombstone-gc` ⚡ | completes the `q5` tombstone GC; new `HARDENING.md` |
| `d1-dashboard-starter` | `web/` (App.tsx, components), `api/server.go` static `http.FileServer` |
| `d2-ai-diagnostics` | `internal/genai/engine.go`, `api/server.go` `handleAIChat` (SSE), `web/src/components/AIChat.tsx` |

⚡ = intentionally improves on the current repo (see the stage's `description.md` for the delta).
