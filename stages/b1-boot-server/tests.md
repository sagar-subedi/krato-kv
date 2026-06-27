# Tests · B1 · Boot the node

Machine-checkable contract. The tester implements exactly these assertions.

## Setup

- Build the attempt with `your_program.sh`.
- Start **1 node**: `your_program.sh --http <PORT>` where `<PORT>` is a free port chosen by the
  tester and also exported as `KRATO_HTTP`.
- Allow up to **5s** for the port to accept connections.

## Cases

### 1. Binds the configured port
- **when** the tester dials `tcp 127.0.0.1:<PORT>` (retrying for up to 5s)
- **then** the connection succeeds.
- **fail detail** captured: full stdout/stderr of the process.

### 2. Health endpoint
- **when** `GET http://127.0.0.1:<PORT>/health`
- **then** status `200` and the response body, trimmed, equals `ok`.

### 3. Honors KRATO_HTTP
- **given** the node is started with the port supplied via `KRATO_HTTP` (flag omitted)
- **then** case 1 still passes (server bound the env-provided port).

### 4. Graceful shutdown
- **when** the tester sends `SIGTERM` (Windows: `os.Process.Kill` fallback is accepted)
- **then** the process exits within **6s** with exit code `0`.
- **fail detail**: "process did not exit within 6s of SIGTERM" + captured logs.

### 5. Startup log line
- **then** stdout/stderr contains a structured log entry with `msg="node started"` and an
  `http_port` field matching `<PORT>`.

## Pass condition

All 5 cases pass. The JSON result emitted by the tester:
```json
{"stage":"b1-boot-server","passed":true,
 "assertions":[{"name":"binds-port","passed":true,"detail":""}, ...],
 "logs":"<captured process output>"}
```
