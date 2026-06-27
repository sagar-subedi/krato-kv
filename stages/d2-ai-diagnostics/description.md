# Stage D2 · AI diagnostics (Bonus)

> Extension: Dashboard & AI · difficulty: medium · **optional**

The capstone flourish: a chat assistant that can answer questions about your *running* cluster by
calling tools against it. It uses Google Gemini with function-calling, streamed to the browser over
Server-Sent Events.

## Background

The pattern is **LLM + tools**: you give the model a few function declarations
(`get_cluster_ring`, `get_cluster_nodes`, `get_event_history`, `get_chaos_status`, `get_key`,
`set_key`). When the model decides it needs cluster data, it emits a function call; your engine runs
the corresponding coordinator/observe method, feeds the result back, and the model continues until
it produces text. Tokens stream to the browser via SSE so answers appear live.

> Requires a `GEMINI_API_KEY` (`KRATO_GEMINI_API_KEY`). The free tier rate-limits (429s under heavy
> use), so the endpoint must degrade gracefully when the engine is unconfigured or throttled.

## Your task

1. Build `genai.Engine` (`google/generative-ai-go`, model `gemini-2.0-flash`) holding a stateful
   chat session and references to the coordinator/events/metrics.
2. Declare the tools and implement `handleFunctionCall` to dispatch to:
   - `get_cluster_ring` → ring snapshot; `get_cluster_nodes` → nodes + metrics;
     `get_event_history` → recent events; `get_chaos_status`;
   - `get_key(key)` → coordinator `Read`; `set_key(key,value)` → coordinator `Write` (quorum).
3. `Chat(ctx, message, out chan<- string)` streams response text into `out`; loop on function calls
   until a text response is produced.
4. `POST /api/ai/chat`: SSE (`Content-Type: text/event-stream`), spawn `Chat`, and
   `fmt.Fprintf(w, "data: %s\n\n", text)` + `flusher.Flush()` per chunk. Return `503` if `ai == nil`.

## Hints

- Gate construction on a non-empty API key; when absent, `NewServer` gets `ai == nil` and the route
  returns `503` (the dashboard hides the chat). The rest of Krato runs fine without it.
- Tool results must be marshaled back to the model as function responses, not plain text.
- Stream incrementally; don't buffer the whole answer, or the "typing" effect is lost.

## How this maps to Krato

`internal/genai/engine.go` (`Engine`, `Chat`, tool declarations, `handleFunctionCall`) and
`internal/api/server.go` `handleAIChat` (SSE). The client is `web/src/components/AIChat.tsx`.

## Tests

See [`tests.md`](./tests.md): mostly contract checks (SSE shape, `503` when unconfigured) since live
LLM output is non-deterministic and rate-limited.
