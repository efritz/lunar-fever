#!/usr/bin/env bash
# purpose: Check the harness: the layering document against the tree and the lint rules, the
#          registration of the custom linters, the skills, AGENTS.md, the struggle log, the
#          plans, and repository paths quoted in Markdown.
# usage:   ./scripts/harness-lint.sh [--check name]...
#          ./scripts/harness-lint.sh struggle-log     # print the struggle log, newest first
#          ./scripts/harness-lint.sh headless-packages   # print the packages that build without cgo
# outputs: findings on stdout, each with the fix
#
# Exit codes: 0 = ran and found nothing, 1 = ran and reported findings, 2 = could not run.
#
# This needs neither cgo nor the network, so it runs inside the Claude sandbox.

set -eo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
source scripts/go-env.sh

# mktemp on macOS ignores TMPDIR unless it is given a template.
DIR="$(mktemp -d "${TMPDIR:-/tmp}/harness-lint.XXXXXX")" || {
    echo "harness-lint.sh: could not make a temporary directory, so nothing was checked." >&2
    exit 2
}
trap 'rm -rf "${DIR}"' EXIT

BIN="${DIR}/harness-lint"
# Without -buildvcs=false the go command looks up the version of the commit to stamp into the
# binary and, inside the sandbox, warns on every run that it could not cache the answer.
if ! CGO_ENABLED=0 go build -buildvcs=false -o "${BIN}" ./dev/harness-lint; then
    echo "harness-lint.sh: could not build dev/harness-lint, so nothing was checked." >&2
    exit 2
fi

"${BIN}" "$@"
