#!/usr/bin/env bash
# purpose: Lint the Go code with golangci-lint and the custom linters in dev/linters.
# usage:   ./scripts/lint.sh [package-path...]
# inputs:  packages as positional args, ./... by default; reads .golangci.yml and .custom-gcl.yml
# outputs: findings on stdout
#
# Exit codes: 0 = lint ran and found nothing, 1 = lint ran and reported findings, 2 = the
# linter could not be built or run, so nothing is known about the tree.
#
# The linter type-checks the packages that link GLFW, which needs cgo, so inside the Claude
# sandbox this has to run with the sandbox off (see AGENTS.md).

set -eo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

incomplete() {
    echo "lint.sh: $1" >&2
    echo "lint.sh: the linter did not run, so this says nothing about the tree." >&2
    exit 2
}

command -v go >/dev/null || incomplete "go is not installed"

GCL_VERSION="$(sed -n 's/^version: *//p' .custom-gcl.yml)"
[[ -n "${GCL_VERSION}" ]] || incomplete "no version in .custom-gcl.yml"

# The custom binary is rebuilt when the linter sources, the pinned golangci-lint version, or
# the Go that builds it change. The last matters because the linter type-checks with the Go
# it was built with and cannot read the standard library of a newer one.
stamp() {
    {
        go env GOVERSION
        cat .custom-gcl.yml
        find dev/linters -type f \( -name '*.go' -o -name 'go.mod' -o -name 'go.sum' \) -not -path '*/testdata/*' -not -name '*_test.go' | LC_ALL=C sort | xargs shasum -a 256
    } | shasum -a 256 | cut -d' ' -f1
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

PACKAGES=("./...")
if [[ $# -gt 0 ]]; then
    PACKAGES=("$@")
fi

status=0
./custom-gcl run "${PACKAGES[@]}" || status=$?

# golangci-lint exits 1 for findings and with other codes when it could not run.
case "${status}" in
    0 | 1) exit "${status}" ;;
    *) incomplete "golangci-lint exited ${status}" ;;
esac
