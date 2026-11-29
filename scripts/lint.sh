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
# the caches when the default ones cannot be written. Building ./custom-gcl the first time
# installs golangci-lint, which needs the network.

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

if [[ ! -x ./custom-gcl || "$(cat ./custom-gcl.stamp 2>/dev/null)" != "${EXPECTED}" ]]; then
    rm -f ./custom-gcl ./custom-gcl.stamp

    GCL="$(command -v golangci-lint || true)"
    if [[ -z "${GCL}" ]] || ! "${GCL}" version 2>/dev/null | grep -q "version ${GCL_VERSION#v} "; then
        GCL="$(go env GOPATH)/bin/golangci-lint-${GCL_VERSION}"
        if [[ ! -x "${GCL}" ]]; then
            echo "Installing golangci-lint ${GCL_VERSION}..."
            GOBIN="$(mktemp -d "${TMPDIR:-/tmp}/golangci-lint.XXXXXX")" || incomplete "could not make a temporary directory"
            GOBIN="${GOBIN}" go install "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@${GCL_VERSION}" ||
                incomplete "could not install golangci-lint ${GCL_VERSION}"
            mv "${GOBIN}/golangci-lint" "${GCL}" || incomplete "could not install golangci-lint ${GCL_VERSION}"
        fi
    fi

    echo "Building golangci-lint with the custom linters..."
    "${GCL}" custom || incomplete "could not build the custom linter binary"
    echo "${EXPECTED}" > ./custom-gcl.stamp
fi

# dev/linters is a module of its own, so it is linted from inside it with the same
# configuration. The layer rules and the custom linters name packages of the game and find
# nothing to say there; what it gets is vet, staticcheck, and unused.
if [[ "${1:-}" == "--linters" ]]; then
    [[ $# -eq 1 ]] || incomplete "--linters takes no packages"
    RUN=(./custom-gcl run --config "${PWD}/.golangci.yml" ./...)
    cd dev/linters
    RUN[0]="../../custom-gcl"
else
    PACKAGES=("./...")
    if [[ $# -gt 0 ]]; then
        PACKAGES=("$@")
    fi
    RUN=(./custom-gcl run "${PACKAGES[@]}")
fi

status=0
"${RUN[@]}" || status=$?

# golangci-lint exits 1 for findings and with other codes when it could not run.
case "${status}" in
    0 | 1) exit "${status}" ;;
    *) incomplete "golangci-lint exited ${status}" ;;
esac
