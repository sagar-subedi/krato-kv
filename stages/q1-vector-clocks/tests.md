# Tests · Q1 · Vector clocks

## Setup

- A `vclockprobe` (provided) imports the attempt's `store` package and prints `Compare`/`Merge`
  results as JSON: `compare '{"a":2}' '{"a":1}'` → `{"result":1}`.
- 1 node on `<PORT>` for the engine-level case.

## Cases

### 1. Compare truth table
| a | b | expected |
|---|---|---|
| `{a:1}` | `{}` | `1` |
| `{}` | `{a:1}` | `-1` |
| `{a:1,b:1}` | `{a:1,b:1}` | `0` |
| `{a:1,b:0}` | `{a:0,b:1}` | `2` (concurrent) |
| `{a:2,b:1}` | `{a:1,b:1}` | `1` |
All rows must match.

### 2. Merge takes element-wise max
- `merge '{"a":2,"b":1}' '{"a":1,"b":5,"c":1}'` → `{"a":2,"b":5,"c":1}`.

### 3. Decode of plain bytes is graceful
- `decode 'hello'` → value `hello`, empty clock, no fatal error.

### 4. Stale write is dropped (engine via HTTP)  ← headline
- This requires the coordinator (lands in Q2). At Q1 the engine-level rule is checked with the
  probe: `setVersioned` with clock `{a:2}`, then `setVersioned` same key with clock `{a:1}` →
  stored value is still the first one. (Re-verified end-to-end in Q3.)

### 5. Round-trip encode/decode
- `encode 'v' '{"x":3}'` then `decode` of the result → value `v`, clock `{x:3}`.

## Pass condition

Cases 1, 2, 3, 5 pass via the probe; case 4 via the probe's `setVersioned` helper.
