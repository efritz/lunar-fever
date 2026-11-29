#!/usr/bin/env bash
# purpose: Run everything a change has to pass before it is committed.
# usage:   ./scripts/check.sh [--short]
# inputs:  --short skips the fixed simulator scenarios, which take about ten seconds
# outputs: one line per step, and the output of the steps that failed
#
# Exit codes: 0 = every step passed, 1 = a step reported a problem, 2 = a step could not run.
#
# The steps, in the order they run:
#   harness   ./scripts/harness-lint.sh
#   build     go build ./internal/... ./dev/...      (compiles every package without linking)
#   headless  the layers docs/layering.md marks headless build and vet, tests included, with
#             CGO_ENABLED=0, and cmd/simulate links without it
#   programs  go build ./cmd/... with external linking (the game, the simulator, and the
#             release server, which is deployed from here, all link)
#   lint      ./scripts/lint.sh, over the game and over dev/linters
#   linters   go test in dev/linters
#   test      go test ./... with external linking
#
# A go command exits 1 both when the code is wrong and when it could not run at all. What
# can be told apart is: the toolchain is checked before the first step, and a step whose
# output says it was the environment that failed (see could_not_run) counts as a 2.
#
# This runs inside the Claude sandbox: scripts/go-env.sh moves the build cache when the
# default one cannot be written. Installing golangci-lint the first time needs the network.

set -o pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

incomplete() {
    echo "check.sh: $1" >&2
    echo "check.sh: nothing was checked, so this says nothing about the tree." >&2
    exit 2
}

SHORT=()
for arg in "$@"; do
    case "${arg}" in
        --short) SHORT=(-short) ;;
        *) incomplete "unknown argument ${arg}; usage: ./scripts/check.sh [--short]" ;;
    esac
done

command -v go >/dev/null || incomplete "go is not installed"
source scripts/go-env.sh

# The windowed packages are cgo, so a missing C compiler would fail every later step with
# what looks like a build error.
[[ "$(go env CGO_ENABLED)" == "1" ]] || incomplete "cgo is disabled (CGO_ENABLED=$(go env CGO_ENABLED)), and the windowed packages need it"
CC_BIN="$(go env CC)"
command -v "${CC_BIN%% *}" >/dev/null || incomplete "the C compiler ${CC_BIN} is not installed, and the windowed packages need it"

LOG="$(mktemp "${TMPDIR:-/tmp}/check.XXXXXX")" || incomplete "could not make a temporary file"
trap 'rm -f "${LOG}"' EXIT
worst=0

# could_not_run reports whether the output of a failed step shows that the environment
# failed and not the code: a cache or file that could not be written, a test binary that
# could not be set up, a module that could not be fetched. The go command warns about the
# module cache's stat files inside the sandbox on every run, which is not a failure.
could_not_run() {
    grep -v '^go: writing stat cache' "${LOG}" | grep -qE 'operation not permitted|permission denied|\[setup failed\]|dial tcp|no such host|cannot find module providing|could not import C|C compiler .* not found'
}

step() {
    local name="$1"
    shift

    local status=0
    "$@" >"${LOG}" 2>&1 || status=$?

    if [[ ${status} -eq 0 ]]; then
        printf 'ok    %s\n' "${name}"
        return
    fi

    if [[ ${status} -eq 1 ]] && could_not_run; then
        status=2
    fi

    printf 'FAIL  %s (exit %d%s)\n' "${name}" "${status}" "$([[ ${status} -eq 1 ]] || echo ', could not run')"
    sed 's/^/      /' "${LOG}"

    # A step that could not run outranks one that found something.
    if [[ ${status} -ne 1 || ${worst} -eq 0 ]]; then
        worst=$((status == 1 ? 1 : 2))
    fi
}

# The packages of the headless layers build and vet without cgo. Vet type-checks the tests
# as well, which a build of cmd/simulate does not reach. Unkeyed struct literals are how
# vectors and colors are written, so that analyzer is off, as it is in .golangci.yml.
headless() {
    local packages
    packages="$(./scripts/harness-lint.sh headless-packages)" || return 2

    # shellcheck disable=SC2086 # one package per line
    CGO_ENABLED=0 go vet -composites=false ${packages} || return 1
    CGO_ENABLED=0 go build -o /dev/null ./cmd/simulate
}

step harness ./scripts/harness-lint.sh
step build go build ./internal/... ./dev/...
step headless headless
step programs go build -ldflags -linkmode=external ./cmd/...
step lint ./scripts/lint.sh
step lint-linters ./scripts/lint.sh --linters
step linters go -C dev/linters test ./...
step test go test -ldflags -linkmode=external "${SHORT[@]}" ./...

exit "${worst}"
