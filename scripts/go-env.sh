# purpose: Point the Go and golangci-lint caches somewhere writable. Sourced, not run.
# usage:   source scripts/go-env.sh
#
# Inside the Claude sandbox the default build cache can be read and not written, and the go
# command then fails with "operation not permitted" on whatever it has not built before. A
# cache under TMPDIR works there. It starts cold, so the first build compiles GLFW again.

if command -v go >/dev/null; then
    cache="$(go env GOCACHE)"
    if ! { mkdir -p "${cache}" && touch "${cache}/.write-test" && rm -f "${cache}/.write-test"; } 2>/dev/null; then
        export GOCACHE="${TMPDIR:-/tmp}/lunar-fever-go-build"
        export GOLANGCI_LINT_CACHE="${GOLANGCI_LINT_CACHE:-${TMPDIR:-/tmp}/lunar-fever-golangci-lint}"
    fi
    unset cache
fi
