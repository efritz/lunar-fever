#!/usr/bin/env bash
# purpose: Lint the Go code with golangci-lint and the custom linters in dev/linters.
# usage:   ./scripts/lint.sh [package-path...]
#          ./scripts/lint.sh --linters     # lint dev/linters, which is a module of its own
# inputs:  packages as positional args, ./... by default; reads .golangci.yml and .custom-gcl.yml
# outputs: findings on stdout
#
# Exit codes: 0 = lint ran and found nothing, 1 = lint ran and reported findings, 2 = the
# linter could not be built or run, so nothing is known about the tree.
#
# This runs inside the Claude sandbox once ./custom-gcl is built: scripts/go-env.sh moves
# the caches when the default ones cannot be written. Building ./custom-gcl clones
# golangci-lint, which needs the network and the sandbox off. It is built again only when
# dev/linters, the pinned golangci-lint, or the Go toolchain changed, and a worktree uses the
# binary of the main checkout while the two agree.

set -eo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

incomplete() {
    echo "lint.sh: $1" >&2
    echo "lint.sh: the linter did not run, so this says nothing about the tree." >&2
    exit 2
}

command -v go >/dev/null || incomplete "go is not installed"
source scripts/go-env.sh

# shasum is a Perl script, which the Claude sandbox does not let run; sha256sum is not.
if command -v sha256sum >/dev/null; then
    sha256() { sha256sum "$@"; }
else
    sha256() { shasum -a 256 "$@"; }
fi

NEEDS_NETWORK="the build clones golangci-lint and writes outside the repository, so in the Claude sandbox rerun ./scripts/lint.sh with the sandbox off"

GCL_VERSION="$(sed -n 's/^version: *//p' .custom-gcl.yml)"
[[ -n "${GCL_VERSION}" ]] || incomplete "no version in .custom-gcl.yml"

# The custom binary is rebuilt when the linter sources, the pinned golangci-lint version, or
# the Go that builds it change. The last matters because the linter type-checks with the Go
# it was built with and cannot read the standard library of a newer one.
stamp() {
    {
        go env GOVERSION
        cat .custom-gcl.yml
        find dev/linters -type f \( -name '*.go' -o -name 'go.mod' -o -name 'go.sum' \) -not -path '*/testdata/*' -not -name '*_test.go' | LC_ALL=C sort | xargs cat
    } | sha256 | cut -d' ' -f1
}

EXPECTED="$(stamp)" || incomplete "could not hash the linter sources"

# The binary is ignored by git, so a new worktree or an exported tree starts without one, and
# building one needs the network. One built from the same sources serves as well: the binary
# of the main checkout, or of a directory in the colon-separated LINT_BINARY_DIRS (which
# check.sh --staged sets), is used when its stamp matches.
MAIN="$(git rev-parse --path-format=absolute --git-common-dir 2>/dev/null || true)"
BIN=""
IFS=: read -r -a DIRS <<<".:${MAIN%/.git}:${LINT_BINARY_DIRS:-}"
for dir in "${DIRS[@]}"; do
    if [[ -n "${dir}" && -x "${dir}/custom-gcl" && "$(cat "${dir}/custom-gcl.stamp" 2>/dev/null)" == "${EXPECTED}" ]]; then
        BIN="$(cd "${dir}" && pwd)/custom-gcl"
        break
    fi
done

if [[ -z "${BIN}" ]]; then
    rm -f ./custom-gcl ./custom-gcl.stamp

    GCL="$(command -v golangci-lint || true)"
    if [[ -z "${GCL}" ]] || ! "${GCL}" version 2>/dev/null | grep -q "version ${GCL_VERSION#v} "; then
        GCL="$(go env GOPATH)/bin/golangci-lint-${GCL_VERSION}"
        if [[ ! -x "${GCL}" ]]; then
            echo "Installing golangci-lint ${GCL_VERSION}..."
            GOBIN="$(mktemp -d "${TMPDIR:-/tmp}/golangci-lint.XXXXXX")" || incomplete "could not make a temporary directory"
            GOBIN="${GOBIN}" go install "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@${GCL_VERSION}" ||
                incomplete "could not install golangci-lint ${GCL_VERSION}; ${NEEDS_NETWORK}"
            mv "${GOBIN}/golangci-lint" "${GCL}" || incomplete "could not install golangci-lint ${GCL_VERSION}; ${NEEDS_NETWORK}"
        fi
    fi

    echo "Building golangci-lint with the custom linters..."
    "${GCL}" custom || incomplete "could not build the custom linter binary; ${NEEDS_NETWORK}"
    echo "${EXPECTED}" > ./custom-gcl.stamp
    BIN="${PWD}/custom-gcl"
fi

# The simulation_determinism linter reads the packages it covers from docs/reference/layering.md when it
# runs, which keeps the document out of the stamp above and so out of the rebuild. But
# golangci-lint caches findings by the sources of a package and the configuration, not by
# files a linter reads, so a package newly marked deterministic would be served its old, empty
# result. The cache therefore has a directory for each version of the lines the linter reads;
# an edit to them starts a cold cache, and an edit to anything else keeps the warm one.
[[ -f docs/reference/layering.md ]] || incomplete "docs/reference/layering.md is missing, and the simulation_determinism linter reads the packages it covers from it"
LAYERING_KEY="$(grep -E '^\*\*(Packages|Deterministic):\*\*' docs/reference/layering.md | sha256 | cut -c1-12)" ||
    incomplete "could not hash docs/reference/layering.md"
CACHE_BASE="${GOLANGCI_LINT_CACHE:-$("${BIN}" cache status | sed -n 's/^Dir: //p')}"
[[ -n "${CACHE_BASE}" ]] || incomplete "could not find the golangci-lint cache directory"
export GOLANGCI_LINT_CACHE="${CACHE_BASE}-layering-${LAYERING_KEY}"

# dev/linters is a module of its own, so it is linted from inside it with the same
# configuration. The layer rules and the custom linters name packages of the game and find
# nothing to say there; what it gets is vet, staticcheck, and unused.
if [[ "${1:-}" == "--linters" ]]; then
    [[ $# -eq 1 ]] || incomplete "--linters takes no packages"
    RUN=("${BIN}" run --allow-serial-runners --config "${PWD}/.golangci.yml" ./...)
    cd dev/linters
else
    PACKAGES=("./...")
    if [[ $# -gt 0 ]]; then
        PACKAGES=("$@")
    fi
    RUN=("${BIN}" run --allow-serial-runners "${PACKAGES[@]}")
fi

# The worktrees of one checkout share a binary, and golangci-lint lets one run at a time
# for each binary: without --allow-serial-runners a second run, from another worktree or
# session, exits at once with "parallel golangci-lint is running". With it the second waits
# for the first.

status=0
"${RUN[@]}" || status=$?

# golangci-lint exits 1 for findings and with other codes when it could not run.
case "${status}" in
    0 | 1) exit "${status}" ;;
    *) incomplete "golangci-lint exited ${status}" ;;
esac
