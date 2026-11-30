#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"

command=${1:-}
if (( $# )); then shift; fi

case "$command" in
    build) mvn clean package "$@" ;;
    jmh|http)
        mvn clean package
        benchmark=JMHSerializationBenchmark
        if [[ "$command" == http ]]; then benchmark=JMHHttpBenchmark; fi
        java_cmd=java
        if [[ -n "${JAVA_HOME:-}" ]]; then java_cmd="$JAVA_HOME/bin/java"; fi
        "$java_cmd" -jar target/java-benchmark.jar ".*${benchmark}.*" -prof gc "$@"
        ;;
    *)
        echo "Usage: $0 {build|jmh|http} [arguments]" >&2
        exit 1
        ;;
esac
