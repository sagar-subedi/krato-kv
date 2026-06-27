# Stage B6 · Config + CLI client

> Base track · Single-Node Store · difficulty: easy

A node that is only configurable by editing source code is not deployable. Wire up a real
configuration loader with the standard precedence (flags > env > file > defaults), then build the
`krato-cli` client so humans can drive the store from a terminal. This completes the **single-node
Krato**.

## Background

Krato uses [Viper](https://github.com/spf13/viper) + [pflag](https://github.com/spf13/pflag) so a
node can be configured three ways, in priority order:

1. **CLI flags** — `--http 18080`
2. **Environment** — `KRATO_HTTP=18080` (prefix `KRATO_`, automatic)
3. **YAML file** — `krato.yaml` in `.` or `/etc/krato/`
4. **Defaults** — baked into the flag definitions

The CLI is a [Cobra](https://github.com/spf13/cobra) app with `get`, `set`, and `delete`
subcommands talking to a node's HTTP API.

## Your task

1. Build a `config.Load() (*Config, error)` that binds these settings with the precedence above:
   `id` (`node1`), `db` (`krato.db`), `wal` (`krato.wal`), `http` (`8080`), `grpc` (`9090`),
   `gossip` (`7070`), `advertise` (`localhost`), `seeds` (csv → `[]string`), `rf` (`3`).
   - `viper.SetEnvPrefix("KRATO")`, `viper.AutomaticEnv()`, `viper.BindPFlags(...)`.
   - `seeds` is a comma-separated string split into a trimmed, non-empty slice.
2. Have the node use this loader (replacing B1's minimal port read).
3. Build `cmd/cli` (`krato-cli`) with Cobra:
   - `krato get <key>` → `GET /keys/<key>`; print value, or `Error: key not found` on `404`.
   - `krato set <key> <value> [--ttl 30s]` → `PUT /keys/<key>` with body and, if `--ttl` set, the
     `X-TTL` header; print `OK` on `201`.
   - `krato delete <key>` → `DELETE /keys/<key>`; print `OK` on `200`.
   - Global `--api` flag (default `http://localhost:18080`).

> **Improvement over today's repo.** The current `krato-cli` has no `--ttl` flag; you add it here
> so the CLI can exercise the TTL feature from B4.

## Hints

- `viper.GetString("gemini_api_key")` reads `KRATO_GEMINI_API_KEY` — include it in `Config` even
  though it is unused until the bonus extension.
- Keep the CLI dumb: it is just an HTTP client. No shared code with the server is required.
- Provide a `krato.yaml.example` documenting the keys.

## How this maps to Krato

`internal/config/config.go` (`Config`, `Load`) and `cmd/cli/main.go` (Cobra commands). You are
matching these directly, plus the new `--ttl` flag and `X-TTL` header on `set`.

## Tests

See [`tests.md`](./tests.md): config precedence (flag overrides env overrides file) and an
end-to-end CLI round-trip.
