#!/bin/sh
set -eu
cd -- "$(dirname -- "$0")"

case "${1:-}" in
    test)
        shift
        exec go test ./... "$@"
        ;;
    interpret)
        shift
        exec go run ./src/cmd/interpreter "$@"
        ;;
esac

exec go run ./src/cmd/assembler "$@"
