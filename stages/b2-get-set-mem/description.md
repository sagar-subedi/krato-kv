# Stage B2 · In-memory GET / SET / DELETE

> Base track · Single-Node Store · difficulty: easy

Now give the node something to store. In this stage you implement Krato's **external KV
contract** against a plain in-memory map. This contract is the stable boundary for the *entire*
rest of the course — every future stage (persistence, replication, gossip) changes what happens
*behind* these endpoints without changing the endpoints themselves.

## Background

Krato exposes two KV surfaces:

- **`/keys/{key}`** — the "raw" API. The value is the request/response **body** (bytes). Used by
  the CLI and the original REST clients.
- **`/api/keys`** — the "JSON" API used by the dashboard.

Defining both now means the tester, the CLI, and the dashboard all have a stable target.

## Your task

Implement an in-memory store (`map[string][]byte` guarded by a `sync.RWMutex`) behind these
routes:

| Method & path | Behavior | Success status |
|---|---|---|
| `PUT /keys/{key}` | store request body as the value | `201 Created` |
| `GET /keys/{key}` | write stored value as the body | `200`, or `404` if absent |
| `DELETE /keys/{key}` | remove the key | `200 OK` |
| `GET /api/keys?key=K` | JSON `{"key":K,"value":V}` | `200`, or `404` if absent |
| `POST /api/keys` | JSON body `{"key":K,"value":V}` → store | `201 Created` |

- An empty key (`/keys/`) is `400 Bad Request`.
- `GET /keys/{key}` sets `Content-Type: application/octet-stream`.

## Hints

- Strip the prefix with `r.URL.Path[len("/keys/"):]`.
- Keep the store as its own type with `Get`/`Set`/`Delete` methods — B3 swaps its internals for
  bbolt, and a clean type makes that painless.
- Return the body verbatim; do not JSON-wrap the `/keys/` responses.

## How this maps to Krato

`internal/api/server.go` — `handleKeys`, `handleGet/handlePut/handleDelete`, and `handleAPIKeys`.
In the finished system these call `coordinator.Read/Write/Delete`; today you call your local store
directly. The coordinator slides in at the `replication-quorum` extension without changing these
handlers' shape.

## Tests

See [`tests.md`](./tests.md): round-trips through both APIs, 404 semantics, and cross-API
consistency (write via `/keys/`, read via `/api/keys`).
