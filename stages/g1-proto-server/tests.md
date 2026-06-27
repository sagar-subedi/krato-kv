# Tests · G1 · gRPC NodeService

## Setup

- 1 node started with `--http <H>` and `--grpc <G>`.
- The tester dials `<G>` with a gRPC client built from the **course's copy** of `node.proto` (the
  tester pins the proto so your generated code must match the field numbers/names in the task).

## Cases

### 1. gRPC server is up
- `Ping{source_node_id:"tester"}` → response with `node_id` equal to the node's configured `--id`.

### 2. Set then Get over gRPC
- `Set{key:"g",value:"v",ttl_ms:0}` → `SetResponse` success.
- `Get{key:"g"}` → `found=true`, `value="v"`.

### 3. Get missing
- `Get{key:"nope"}` → `found=false` (not an RPC error).

### 4. Delete over gRPC
- `Set{key:"d",value:"x"}`; `Delete{key:"d"}`; `Get{key:"d"}` → `found=false`.

### 5. TTL via ttl_ms
- `Set{key:"t",value:"v",ttl_ms:1000}`; immediate `Get` → `found=true`; after `1.5s`,
  `Get` → `found=false`.

### 6. Keys lists stored keys
- `Set` keys `k1,k2,k3`; `Keys{}` → response contains all three (order-independent).

### 7. HTTP still works
- `GET /keys/g` over HTTP → `200` body `v` (gRPC and HTTP share one engine).

## Pass condition

All 7 cases pass.
