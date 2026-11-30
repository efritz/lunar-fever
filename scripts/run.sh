#!/usr/bin/env bash
# purpose: Run the game, or another windowed command, with the external linking that GLFW needs.
# usage:   ./scripts/run.sh [package]     # default ./cmd/lunar-fever
#
# This opens a window and builds with cgo, so it does not run inside the Claude sandbox.

set -eo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

source scripts/go-env.sh

exec go run -ldflags -linkmode=external "${1:-./cmd/lunar-fever}"
