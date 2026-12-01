#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"

command=${1:-}
if (( $# )); then shift; fi

case "$command" in
    deps) go mod download ;;
    generate) bash generate_protobuf.sh && bash generate_flatbuffers.sh ;;
    bench)
        go test -run='^$' -bench='^BenchmarkSerialization$' -count=3 -benchtime=2s -benchmem "$@" 2>&1 | tee bench-latest.txt
        ;;
    http)
        go test -run='^$' -bench='^BenchmarkHTTP$' -count=3 -benchtime=2s -benchmem "$@" 2>&1 | tee bench-http-latest.txt
        ;;
    build) go test -run='^$' ./... ;;
    clean) rm -f bench.txt ;;
    *)
        echo "Usage: $0 {deps|generate|bench|http|build|clean} [go test arguments]" >&2
        exit 1
        ;;
esac
