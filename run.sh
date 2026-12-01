#!/bin/sh
set -eu
cd -- "$(dirname -- "$0")"

if [ "${1:-}" = test ]; then
    shift
    exec go test ./... "$@"
fi

exec go run ./src/cmd/assembler "$@"
