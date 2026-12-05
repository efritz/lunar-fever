#!/usr/bin/env bash
# purpose: Make the files that are built from a generator and are not committed.
# usage:   ./scripts/generate.sh
# generates: assets/sounds
# generates: assets/atlases
#
# Run by check.sh, run.sh, and release-build.sh, so by CI and by a release as well. Run it
# yourself before a bare `go build` or `go test`: the game plays no sound without its sounds,
# and TestEveryCueHasAFileThatCanBePlayed fails.
#
# The `# generates:` lines above name what is made, each a path in the repository. They are
# what harness-lint reads to hold that none of it is committed (docs/reference/conventions.md, under
# Generated files). A generator is deterministic, so running this again changes nothing.
#
# assets/sounds is written by dev/soundgen, which uses only the standard library.
# assets/atlases is written by dev/atlaspack, which does too: it packs assets/source into the
# atlases the game draws from, and fails when a pack.json does not match the files beside it.

set -eu -o pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

source scripts/go-env.sh

go -C dev/soundgen run . ../../assets/sounds >/dev/null
go -C dev/atlaspack run . ../../assets/source ../../assets/atlases >/dev/null
