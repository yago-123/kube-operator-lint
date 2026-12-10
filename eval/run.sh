#!/bin/sh
set -eu

cd "$(dirname "$0")/.."
root=$PWD
mode=${1:-scan}
selected=${2:-all}

fail() {
    printf '%s\n' "$2" >&2
    exit "$1"
}

[ "$#" -le 2 ] || fail 2 "Too many arguments"
case "$mode" in
    scan|bench) ;;
    *) fail 2 "Unknown evaluation mode: $mode" ;;
esac
case "$selected" in
    all|capsule|cloudnative-pg|cluster-api|external-secrets|kustomize-controller|rook) ;;
    *) fail 2 "Unknown evaluation project: $selected" ;;
esac

mkdir -p .cache
report=$(mktemp -d "$root/.cache/eval.XXXXXX")
case "$mode" in
    bench)
        cp eval/bench.exclude "$report/bench.exclude"
        KOL_EVAL_EXCLUDE=$(cat "$report/bench.exclude")
        export KOL_EVAL_EXCLUDE
        go test -c -o "$report/analyzers.test" ./analyzers
        ;;
    scan) go build -o "$report/kube-operator-lint" ./cmd/kube-operator-lint ;;
esac
printf 'Reports: %s\n' "$report"

run_project() (
    project=$1
    shift

    path="eval/projects/$project"
    [ -f "$path/go.mod" ] || fail 1 "Missing $project. Run git submodule update --init --depth 1."

    expected=$(git rev-parse ":$path") || exit 1
    cd "$path" || exit 1
    revision=$(git rev-parse HEAD) || exit 1
    changes=$(git status --porcelain) || exit 1
    [ "$revision" = "$expected" ] && [ -z "$changes" ] ||
        fail 1 "Expected a clean checkout of $project at $expected."

    cache=$(mktemp -d "$report/cache.XXXXXX") || exit 1
    trap 'rm -rf -- "$cache"' EXIT
    export GOCACHE="$cache/build" GOMODCACHE="$cache/modules" GOPATH="$cache/gopath"
    export GOWORK=off GOFLAGS='-mod=readonly -modcacherw' GOTOOLCHAIN=local

    sample="$report/$project"
    mkdir -p "$sample" || exit 1
    printf 'commit=%s\nmode=%s\n' "$revision" "$mode" > "$sample/run.txt" || exit 1
    printf 'package=%s\n' "$@" >> "$sample/run.txt" || exit 1

    code=0
    case "$mode" in
        bench)
            KOL_EVAL_PROJECT_DIR="$PWD" KOL_EVAL_PACKAGES="$*" \
                "$report/analyzers.test" -test.run '^$' -test.bench '^BenchmarkOperator$' -test.benchmem \
                -test.count "${KOL_EVAL_BENCH_COUNT:-1}" -test.benchtime "${KOL_EVAL_BENCH_TIME:-1s}" \
                > "$sample/bench.txt" 2>&1 || code=$?
            ;;
        scan)
            "$report/kube-operator-lint" -test=false "$@" \
                > "$sample/stdout.log" 2> "$sample/diagnostics.log" || code=$?
            ;;
    esac
    printf 'exit=%s\n' "$code" >> "$sample/run.txt" || exit 1

    if [ "$mode" = bench ]; then
        [ "$code" -eq 0 ] || fail "$code" "$project: Go benchmark failed, see $sample/bench.txt"
        cat "$sample/bench.txt"
        exit $?
    fi

    # Text mode exits 3 for findings and 1 for analysis failures.
    case "$code" in
        0) printf '%s: no findings\n' "$project" ;;
        3) printf '%s: findings in %s\n' "$project" "$sample/diagnostics.log" ;;
        *) fail 1 "$project: scan failed, see $sample/diagnostics.log" ;;
    esac
)

status=0
scan_project() {
    project=$1
    shift
    if [ "$selected" = all ] || [ "$selected" = "$project" ]; then
        run_project "$project" "$@" || status=1
    fi
}

scan_project capsule ./internal/controllers/...
scan_project cloudnative-pg ./internal/controller/...
scan_project cluster-api ./controllers/... ./internal/controllers/...
scan_project external-secrets ./pkg/controllers/...
scan_project kustomize-controller ./internal/controller/...
scan_project rook ./pkg/operator/ceph/...
exit "$status"
