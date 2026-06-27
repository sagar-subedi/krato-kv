# Tests · B2 · In-memory GET / SET / DELETE

## Setup

- 1 node on a tester-chosen `<PORT>`.

## Cases

### 1. PUT then GET round-trip (raw API)
- `PUT /keys/foo` body `bar` → status `201`.
- `GET /keys/foo` → status `200`, body equals `bar`,
  `Content-Type: application/octet-stream`.

### 2. GET missing key
- `GET /keys/does-not-exist` → status `404`.

### 3. DELETE
- `PUT /keys/tmp` body `x` → `201`.
- `DELETE /keys/tmp` → `200`.
- `GET /keys/tmp` → `404`.

### 4. Empty key rejected
- `GET /keys/` → status `400`.

### 5. JSON API round-trip
- `POST /api/keys` body `{"key":"jk","value":"jv"}` → `201`.
- `GET /api/keys?key=jk` → `200`, JSON body decodes to `{"key":"jk","value":"jv"}`.
- `GET /api/keys?key=missing` → `404`.

### 6. Cross-API consistency
- `PUT /keys/shared` body `42` → `201`.
- `GET /api/keys?key=shared` → `200`, `.value == "42"`.

### 7. Binary-safe values
- `PUT /keys/bin` with body bytes `{0x00,0x01,0xff}` → `201`.
- `GET /keys/bin` → body equals those exact 3 bytes.

## Pass condition

All 7 cases pass.
