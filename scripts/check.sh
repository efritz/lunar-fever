#!/usr/bin/env bash
# purpose: Run everything a change has to pass before it is committed.
# usage:   ./scripts/check.sh [--short] [--staged]
# inputs:  --short   skips the fixed simulator scenarios, which take about five seconds
#          --staged  checks the index and not the working tree: what `git commit` would
#                    record, without the unstaged and untracked work of another session
# outputs: one line per step with the seconds it took, the output of the steps that failed,
#          and a last line that says what the exit code is
#
# Exit codes: 0 = every step passed, 1 = a step reported a problem, 2 = a step could not run.
#
# The steps, in the order they run:
#   generate      ./scripts/generate.sh, which makes the files that are not committed
#   harness       ./scripts/harness-lint.sh
#   build         go build ./internal/... ./dev/...   (compiles every package without linking)
#   headless      the layers docs/reference/layering.md marks headless build and vet, tests included,
#                 with CGO_ENABLED=0, and cmd/simulate and cmd/scale link without it
#   programs      go build ./cmd/... with external linking (the game, the simulator, and the
#                 release server, which is deployed from here, all link)
#   cross         vet of the updater, the release server, and cmd/relsign for windows, linux, and
#                 darwin on amd64 without cgo, so that what only runs on a platform nobody tests
#                 on (the Windows removal of the binary an update leaves) still compiles
#   lint          ./scripts/lint.sh, over the game
#   lint-linters  ./scripts/lint.sh --linters, over dev/linters
#   linters       go test in dev/linters
#   atlaspack     go test in dev/atlaspack, the packer that makes the atlases
#   test          go test ./... with external linking
#
# When build fails, the steps that compile the same packages (headless, programs, cross, lint, and
# test) are skipped: each would report the same error again, and lint would report what
# follows from it as findings of its own.
#
# A go command exits 1 both when the code is wrong and when it could not run at all. What
# can be told apart is: the toolchain is checked before the first step, and a step whose
# output says it was the environment that failed (see could_not_run) counts as a 2.
#
# This runs inside the Claude sandbox: scripts/go-env.sh moves the build cache when the
# default one cannot be written. Building ./custom-gcl needs the network (scripts/lint.sh).

set -o pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

incomplete() {
    echo "check.sh: $1" >&2
    echo "check.sh: exit 2: nothing was checked, so this says nothing about the tree." >&2
    exit 2
}

SHORT=()
STAGED=0
for arg in "$@"; do
    case "${arg}" in
        --short) SHORT=(-short) ;;
        --staged) STAGED=1 ;;
        *) incomplete "unknown argument ${arg}; usage: ./scripts/check.sh [--short] [--staged]" ;;
    esac
done

command -v go >/dev/null || incomplete "go is not installed"

# The index is exported to a scratch directory and checked there by its own copy of this
# script. The directory is made a repository because harness-lint lists files through git.
if [[ ${STAGED} -eq 1 ]]; then
    TREE="$(mktemp -d "${TMPDIR:-/tmp}/check-staged.XXXXXX")" || incomplete "could not make a temporary directory"
    trap 'rm -rf "${TREE}"' EXIT

    MAIN="$(git rev-parse --path-format=absolute --git-common-dir)" || incomplete "this is not a git repository"
    git checkout-index --all --prefix="${TREE}/" || incomplete "could not export the index"
    git -C "${TREE}" init --quiet || incomplete "could not make the exported index a repository"
    [[ -x "${TREE}/scripts/check.sh" ]] || incomplete "the index holds no scripts/check.sh"

    echo "check.sh: checking the index, exported to ${TREE}"
    LINT_BINARY_DIRS="${PWD}:${MAIN%/.git}" "${TREE}/scripts/check.sh" ${SHORT[@]+--short}
    exit $?
fi

source scripts/go-env.sh

# The windowed packages are cgo, so a missing C compiler would fail every later step with
# what looks like a build error.
[[ "$(go env CGO_ENABLED)" == "1" ]] || incomplete "cgo is disabled (CGO_ENABLED=$(go env CGO_ENABLED)), and the windowed packages need it"
CC_BIN="$(go env CC)"
command -v "${CC_BIN%% *}" >/dev/null || incomplete "the C compiler ${CC_BIN} is not installed, and the windowed packages need it"

LOG="$(mktemp "${TMPDIR:-/tmp}/check.XXXXXX")" || incomplete "could not make a temporary file"
trap 'rm -f "${LOG}"' EXIT
worst=0
failed=()

# could_not_run reports whether the output of a failed step shows that the environment
# failed and not the code: a cache or file that could not be written, a test binary that
# could not be set up, a module that could not be fetched. The go command warns about the
# module cache's stat files inside the sandbox on every run, which is not a failure.
could_not_run() {
    grep -v '^go: writing stat cache' "${LOG}" | grep -qE 'operation not permitted|permission denied|\[setup failed\]|dial tcp|no such host|cannot find module providing|could not import C|C compiler .* not found'
}

# step runs one step and prints its line, and its output when it failed. It returns 1 when
# the step failed, so that the steps that would repeat the failure can be skipped.
step() {
    local name="$1"
    shift

    local status=0 started=${SECONDS}
    "$@" >"${LOG}" 2>&1 || status=$?
    local took=$((SECONDS - started))

    if [[ ${status} -eq 0 ]]; then
        printf 'ok    %-12s %3ds\n' "${name}" "${took}"
        return 0
    fi

    if [[ ${status} -eq 1 ]] && could_not_run; then
        status=2
    fi

    printf 'FAIL  %-12s %3ds (exit %d%s)\n' "${name}" "${took}" "${status}" "$([[ ${status} -eq 1 ]] || echo ', could not run')"

    # What is left out says nothing about the failure: the sandbox's warning about the module
    # cache, and the packages whose tests passed or that have none.
    grep -vE '^go: writing stat cache|^ok  	|^\?   	.*\[no test files\]$' "${LOG}" | sed 's/^/      /'

    failed+=("${name}")

    # A step that could not run outranks one that found something.
    if [[ ${status} -ne 1 || ${worst} -eq 0 ]]; then
        worst=$((status == 1 ? 1 : 2))
    fi

    return 1
}

# skip prints the line of a step that was not run because build failed, which has already
# made the exit code nonzero.
skip() {
    printf 'skip  %-12s      (build failed, and this would report the same error)\n' "$1"
}

# The packages of the headless layers build and vet without cgo. Vet type-checks the tests
# as well, which a build of cmd/simulate does not reach. Unkeyed struct literals are how
# vectors and colors are written, so that analyzer is off, as it is in .golangci.yml.
headless() {
    local packages
    packages="$(./scripts/harness-lint.sh headless-packages)" || return 2

    # shellcheck disable=SC2086 # one package per line
    CGO_ENABLED=0 go vet -composites=false ${packages} || return 1
    CGO_ENABLED=0 go build -o /dev/null ./cmd/simulate ./cmd/scale
}

# The release path has code for platforms that this machine is not: the update removes its
# leftover differently on Windows, and the server runs on Linux. They are checked by compiling, tests
# included, since nothing runs them there. None of these packages needs cgo.
cross() {
    local goos
    for goos in windows linux darwin; do
        echo "GOOS=${goos}"
        GOOS="${goos}" GOARCH=amd64 CGO_ENABLED=0 go vet -composites=false ./internal/updates ./cmd/server ./cmd/relsign || return 1
    done
}

# The sounds are not committed, and the build, the tests, and the harness read them.
step generate ./scripts/generate.sh

step harness ./scripts/harness-lint.sh

built=1
step build go build ./internal/... ./dev/... || built=0

if [[ ${built} -eq 1 ]]; then
    step headless headless
    step programs go build -ldflags -linkmode=external ./cmd/...
    step cross cross
    step lint ./scripts/lint.sh
else
    skip headless
    skip programs
    skip cross
    skip lint
fi

step lint-linters ./scripts/lint.sh --linters
step linters go -C dev/linters test ./...
step atlaspack go -C dev/atlaspack test ./...

if [[ ${built} -eq 1 ]]; then
    step test go test -ldflags -linkmode=external "${SHORT[@]}" ./...
else
    skip test
fi

case "${worst}" in
    0) echo "check.sh: exit 0: every step passed." ;;
    1) echo "check.sh: exit 1: failed: ${failed[*]}." ;;
    *) echo "check.sh: exit 2: failed: ${failed[*]}. A step could not run, so this is not a verdict on the tree." ;;
esac

exit "${worst}"
