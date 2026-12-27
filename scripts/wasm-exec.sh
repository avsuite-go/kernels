#!/usr/bin/env bash
# Runs a WebAssembly test in Node.js. The environment of a CI job is too large for the program of Go that does this, so the script
# removes the environment.
#
# Usage: go test -exec scripts/wasm-exec.sh PACKAGE...
set -euo pipefail
exec env -i PATH="$PATH" "$(go env GOROOT)/lib/wasm/go_js_wasm_exec" "$@"
