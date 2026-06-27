# Tests · D1 · Wire the dashboard (Bonus)

## Setup

- 1+ node on `<PORT>`, with a built `web/dist` present.

## Cases

### 1. Dashboard is served
- `GET /` → `200` and `Content-Type: text/html`; body contains the app root (`<div id="root">`).

### 2. Data endpoints the UI needs respond
- `GET /api/nodes`, `GET /api/cluster/ring`, `GET /api/cluster/keys` each → `200` with the shapes
  from O3/R2.

### 3. WebSocket upgrades
- `GET /ws` with WS upgrade headers → `101 Switching Protocols`.

### 4. Static asset served
- A built asset under `/assets/...` referenced by `index.html` → `200`.

## Pass condition

Cases 1–3 pass. This stage's UI behavior is otherwise verified by eye (`make -C course dashboard`
is the *course* dashboard; this is Krato's own dashboard served by your node).
