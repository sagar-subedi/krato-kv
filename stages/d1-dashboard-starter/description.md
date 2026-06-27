# Stage D1 · Wire the dashboard (Bonus)

> Extension: Dashboard & AI · difficulty: easy · **optional**

Your cluster is fully functional headless. This bonus stage gives it eyes: Krato's React/D3
observability dashboard. To honor the course's focus on the *backend*, the UI is **provided as
starter code** — your job is to *wire it to your backend*, not to design components or write CSS.

## Background

The dashboard is a single-page React app (Vite + Tailwind + D3) that:
- fetches topology from `/api/nodes`, `/api/cluster/ring`, `/api/cluster/keys`,
- subscribes to `/ws` for live events,
- renders the hash ring with D3 and animates key operations and node failures.

It is served as static files from `web/dist` by your existing HTTP server (you already added the
`http.FileServer` fallback route at `/`).

## Your task

1. Copy the provided starter from `course/starter-templates/web/` into your attempt's `web/`.
2. Set the API base so the app talks to your node (same-origin in production; `localhost:<http>` in
   dev via Vite proxy).
3. Confirm the three fetches and the WebSocket connect, and that the D3 ring renders your live
   nodes.
4. Add the static-file route so a built `web/dist` is served at `/`.
5. Build (`npm run build`) and verify the dashboard loads from the Go server.

## Hints

- The provided `App.tsx` already implements the auto-reconnect contract from O4 (backoff to 15s,
  30s client ping). Don't reimplement it — just point it at your `/ws`.
- The D3 component expects the `/api/cluster/ring` snapshot shape (`{ "<hash>": "<nodeId>" }`) from
  R2 — if your ring renders empty, check that endpoint.
- `vite.config.ts` includes a dev proxy to the Go server; adjust the target port to your `--http`.

## How this maps to Krato

`web/` in its entirety: `App.tsx`, `components/HashRing.tsx`, `EventLog.tsx`, `NodeExplorer.tsx`,
and `internal/api/server.go`'s static `http.FileServer` route. You're integrating, not authoring.

## Tests

See [`tests.md`](./tests.md): the built dashboard is served and its data endpoints respond. (UI
rendering itself is verified manually — the tester only checks the HTTP surface the UI depends on.)
