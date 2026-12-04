#!/usr/bin/env bash
# purpose: Play the real game by script and save what it draws as PNGs, for something other than a
#          person to look at. The window is not shown, and the game has no sound and no network.
# usage:   ./scripts/screenshot.sh -out /tmp/game.png                  # the game, after half a second
#          ./scripts/screenshot.sh -help                                # the verbs, screens, and keys
#
# This opens a window and builds with cgo. It has been run inside the Claude sandbox, where the
# build cache is moved by scripts/go-env.sh; if a window cannot be made there, it needs the sandbox off.

set -eo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

source scripts/go-env.sh

# The sounds are not committed, and the game that is built embeds them.
./scripts/generate.sh >/dev/null

exec go run -ldflags "-linkmode=external" ./cmd/screenshot "$@"
