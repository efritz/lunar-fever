#!/usr/bin/env bash
# purpose: Run the go command with a writable build cache and, for build, test, and run, with
#          external linking, in one command that needs no `source` and no `&&`.
# usage:   ./scripts/go.sh <go arguments>, such as ./scripts/go.sh test ./internal/game/world/...
# outputs: whatever go prints, and a note on stderr when a worktree started behind main
#
# Exit codes: what the go command exits with, and 2 when it could not be started.
#
# An agent in a worktree is refused `source scripts/go-env.sh` and commands joined with `&&`,
# and this is the same thing as one program. -ldflags is added only to build, test, and run,
# and only when the arguments carry none of their own, since vet and list refuse it.

cd "$(dirname "${BASH_SOURCE[0]}")/.." || exit 2
source scripts/go-env.sh
command -v go >/dev/null || { echo "go.sh: go is not installed" >&2; exit 2; }

args=("$@")
case "${1:-}" in
    build|test|run)
        if [[ " $* " != *" -ldflags"* ]]; then
            args=("$1" -ldflags -linkmode=external "${@:2}")
        fi
        ;;
esac
exec go "${args[@]}"
