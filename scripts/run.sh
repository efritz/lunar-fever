#!/usr/bin/env bash
# purpose: Run the game, or another windowed command, with the external linking that GLFW needs.
# usage:   ./scripts/run.sh [package]     # default ./cmd/lunar-fever
#
# This opens a window and builds with cgo, so it does not run inside the Claude sandbox.

set -eo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

source scripts/go-env.sh

# The sounds are not committed.
./scripts/generate.sh

# The update entry of the main menu names this as the running version (internal/updates):
# the commit that is checked out, with -dirty when the tree has changes that are not in it.
# No tag is matched, so that a build from a checkout is never named like a release.
VERSION="dev ($(git describe --always --dirty --exclude '*'))"

exec go run -ldflags "-linkmode=external -X 'github.com/efritz/lunar-fever/internal/updates.version=$VERSION'" "${1:-./cmd/lunar-fever}"
