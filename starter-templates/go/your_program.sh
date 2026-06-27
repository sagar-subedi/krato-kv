#!/usr/bin/env bash
# Builds and runs your Krato node. The course tester invokes this script to start node
# processes, forwarding flags like --http / --grpc / --gossip / --seeds.
#
# Keep stdout/stderr clean of anything but your node's own logs — the tester captures them.
set -euo pipefail

BIN="${TMPDIR:-/tmp}/krato-node"

# Build quietly; surface compile errors to stderr.
( cd "$(dirname "$0")" && go build -o "$BIN" ./cmd/node ) 1>&2

exec "$BIN" "$@"
