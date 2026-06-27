# Stage G1 · gRPC NodeService

> Extension: Inter-Node RPC · difficulty: medium

A key's replicas live on *other* machines, so a node must be able to read and write on a peer's
behalf. Krato uses **gRPC** for this internal traffic: it is fast, strongly typed via Protocol
Buffers, and gives you streaming and deadlines for free. In this stage you define the wire contract
and implement the server side.

## Background

You define the service once in `proto/node.proto`, generate Go types with `protoc`, and implement
the generated server interface. The internal API is deliberately *lower-level* than the HTTP API:
it speaks in vector clocks and TTL-milliseconds because it is the substrate the coordinator builds
quorum logic on top of.

## Your task

1. Write `proto/node.proto`:
   ```proto
   service NodeService {
     rpc Get(GetRequest) returns (GetResponse);
     rpc Set(SetRequest) returns (SetResponse);
     rpc Delete(DeleteRequest) returns (DeleteResponse);
     rpc Keys(KeysRequest) returns (KeysResponse);
     rpc Ping(PingRequest) returns (PingResponse);
   }
   message GetResponse  { bytes value = 1; bool found = 2;
                          map<string,int64> vector_clock = 3; int64 expires_at_ms = 4; }
   message SetRequest   { string key = 1; bytes value = 2; int64 ttl_ms = 3;
                          map<string,int64> vector_clock = 4; }
   // … GetRequest{key}, DeleteRequest{key}, Keys*, Ping{source_node_id}/Ping{node_id}
   ```
2. Generate code (`protoc --go_out --go-grpc_out`) into `internal/rpc/`.
3. Implement `NodeServer` over your `Engine`:
   - `Get` → `engine.Get`; populate `found`, and (once versioning exists in Q1) the vector clock.
   - `Set` → `engine.SetWithTTL` (or `SetVersioned` after Q1); `ttl_ms` of 0 means no TTL.
   - `Delete` → `engine.Delete`.
   - `Keys` → `engine.Scan(nil)` keys.
   - `Ping` → echo the responding node's ID (this is the liveness primitive).
4. Start the gRPC server on the `--grpc` port alongside the HTTP server.

## Hints

- Until Q1 lands, store the vector clock as an empty map — the field exists so the wire format is
  stable, but you don't populate it yet.
- TTL on the wire is **milliseconds** (`int64`); convert to/from `time.Duration` at the boundary.
- Commit the generated `*.pb.go` files (CodeCrafters graders don't run `protoc`); document the
  `protoc` command in a `Makefile`/`buf.gen.yaml` for regeneration.

## How this maps to Krato

`proto/node.proto`, `internal/rpc/node.pb.go`, `internal/rpc/node_grpc.pb.go`, and
`internal/rpc/server.go` (`NodeServer`). Reproduced directly.

## Tests

The tester acts as a **gRPC client** against your node's `--grpc` port. See [`tests.md`](./tests.md).
