#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"

command=${1:-}
if (( $# )); then shift; fi

case "$command" in
    build) mvn clean package "$@" ;;
    jmh|http)
        mvn clean package
        java_cmd=java
        if [[ -n "${JAVA_HOME:-}" ]]; then java_cmd="$JAVA_HOME/bin/java"; fi
        if [[ "$command" == http ]]; then
            "$java_cmd" -jar target/java-benchmark.jar '.*JMHHttpBenchmark.*' -prof gc "$@" 2>&1 | tee bench-http-latest.txt
        else
            "$java_cmd" -jar target/java-benchmark.jar '.*JMHSerializationBenchmark.*' -prof gc "$@" 2>&1 | tee bench-latest.txt
        fi
        ;;
    *)
        echo "Usage: $0 {build|jmh|http} [arguments]" >&2
        exit 1
        ;;
esac
