#!/usr/bin/env bash
# purpose: Build the release binaries (macOS on Apple Silicon, and Windows) and their checksums.
# usage:   ./scripts/release-build.sh [output-dir]     # default: the repository root
# env:     VERSION names the release in the binaries; default: git describe
#          RELEASE_TIME is the time of the release in seconds since the epoch, linked into the
#          binaries and written in the manifest, which a game compares to refuse an older
#          release; default: now. scripts/release.sh decides it once for both.
#          RELEASE_PUBLIC_KEYS (required) is the comma separated list of base64 public keys that
#          the binaries trust to sign a release (cmd/relsign generate makes one). A release
#          build without one is refused: such a binary would not verify its updates.
# outputs: lunar-fever-darwin-arm64_<timestamp>, lunar-fever-windows-amd64_<timestamp>.exe, and
#          a .sum256 for each, in the output directory
#
# Needs mingw-w64 for the Windows build.

set -eu -o pipefail
SCRATCH_DIR="$(cd "${1:-$(dirname "${BASH_SOURCE[0]}")/..}" && pwd)"
cd "$(dirname "${BASH_SOURCE[0]}")/.."

source scripts/go-env.sh

if [[ -z "${RELEASE_PUBLIC_KEYS:-}" ]]; then
    echo "release-build.sh: RELEASE_PUBLIC_KEYS is not set, and a release that holds no public key does not verify its updates." >&2
    exit 1
fi

# The sounds are not committed, and are embedded in the binaries.
./scripts/generate.sh

# The game shows this beside the version of the update it is offered (internal/updates).
VERSION="${VERSION:-$(git describe --tags --always --dirty)}"
RELEASE_TIME="${RELEASE_TIME:-$(date +%s)}"
VERSION_FLAG="-X github.com/efritz/lunar-fever/internal/updates.version=$VERSION -X github.com/efritz/lunar-fever/internal/updates.releaseTime=$RELEASE_TIME -X github.com/efritz/lunar-fever/internal/updates.publicKeys=$RELEASE_PUBLIC_KEYS"

# Add timestamp to filenames
TIMESTAMP=$(date +"%Y%m%d_%H%M%S")

echo 'Compiling for Apple Silicon...'
env GOOS='darwin' \
    GOARCH='arm64' \
    go build \
        -ldflags "-linkmode=external $VERSION_FLAG" \
        -o "$SCRATCH_DIR/lunar-fever-darwin-arm64_$TIMESTAMP" \
        ./cmd/lunar-fever
shasum -a 256 "$SCRATCH_DIR/lunar-fever-darwin-arm64_$TIMESTAMP" | cut -d' ' -f1 > "$SCRATCH_DIR/lunar-fever-darwin-arm64_$TIMESTAMP.sum256"
echo 'Done.'

# Cross-compiling the cgo that GLFW needs takes a Windows C compiler: `brew install mingw-w64`.
# -H=windowsgui keeps Windows from opening a console window beside the game.
echo 'Compiling for Windows...'
env GOOS='windows' \
    GOARCH='amd64' \
    CGO_ENABLED='1' \
    CC='x86_64-w64-mingw32-gcc' \
    go build \
        -ldflags "-linkmode=external -H=windowsgui $VERSION_FLAG" \
        -o "$SCRATCH_DIR/lunar-fever-windows-amd64_$TIMESTAMP.exe" \
        ./cmd/lunar-fever
shasum -a 256 "$SCRATCH_DIR/lunar-fever-windows-amd64_$TIMESTAMP.exe" | cut -d' ' -f1 > "$SCRATCH_DIR/lunar-fever-windows-amd64_$TIMESTAMP.exe.sum256"
echo 'Done.'
