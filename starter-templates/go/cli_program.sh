#!/usr/bin/env bash
# Builds and runs the krato-cli client. Used by the B6 tests.
set -euo pipefail

BIN="${TMPDIR:-/tmp}/krato-cli"
( cd "$(dirname "$0")" && go build -o "$BIN" ./cmd/cli ) 1>&2
exec "$BIN" "$@"
