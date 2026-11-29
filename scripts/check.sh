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
#   headless  CGO_ENABLED=0 go build ./cmd/simulate  (the world still builds without a window)
#   lint      ./scripts/lint.sh
#   linters   go test in dev/linters
#   test      go test ./... with external linking
#
# Lint and the tests of the windowed packages need cgo, so inside the Claude sandbox this has
# to run with the sandbox off (see AGENTS.md).

set -o pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

SHORT=()
if [[ "${1:-}" == "--short" ]]; then
    SHORT=(-short)
fi

LOG="$(mktemp "${TMPDIR:-/tmp}/check.XXXXXX")" || exit 2
trap 'rm -f "${LOG}"' EXIT
worst=0

step() {
    local name="$1"
    shift

    local status=0
    "$@" >"${LOG}" 2>&1 || status=$?

    if [[ ${status} -eq 0 ]]; then
        printf 'ok    %s\n' "${name}"
        return
    fi

    printf 'FAIL  %s (exit %d)\n' "${name}" "${status}"
    sed 's/^/      /' "${LOG}"

    # A step that could not run outranks one that found something.
    if [[ ${status} -ne 1 || ${worst} -eq 0 ]]; then
        worst=$((status == 1 ? 1 : 2))
    fi
}

step harness ./scripts/harness-lint.sh
step build go build ./internal/... ./dev/...
step headless env CGO_ENABLED=0 go build -o /dev/null ./cmd/simulate
step lint ./scripts/lint.sh
step linters go -C dev/linters test ./...
step test go test -ldflags -linkmode=external "${SHORT[@]}" ./...

exit "${worst}"
