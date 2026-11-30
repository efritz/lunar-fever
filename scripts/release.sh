#!/usr/bin/env bash
# purpose: Build a release, write its manifest, and upload every file.
# usage:   AUTH_PASSWORD=... ./scripts/release.sh
#
# Needs jq and curl. The upload publishes to lunarfever.com.

set -eu -o pipefail
cd "$(dirname "${BASH_SOURCE[0]}")"

SCRATCH_DIR=$(mktemp -d)
echo "Using scratch directory: $SCRATCH_DIR"
mkdir -p "$SCRATCH_DIR"
trap 'rm -rf "$SCRATCH_DIR"' EXIT

# The binaries and the manifest name the release the same, so it is decided once, here.
VERSION="$(git describe --tags --always --dirty)"
export VERSION
echo "Releasing $VERSION"

echo "Running build script..."
./release-build.sh "$SCRATCH_DIR"

echo "Generating manifest.json..."
TEMP_MANIFEST=$(mktemp)
ls -1 "$SCRATCH_DIR" | jq -R -s --arg version "$VERSION" 'split("\n") | map(select(length > 0)) | {version: $version, files: .}' > "$TEMP_MANIFEST"
mv "$TEMP_MANIFEST" "$SCRATCH_DIR/manifest.json"

for file in "$SCRATCH_DIR"/*; do
    if [[ -f "$file" ]]; then
        ./release-upload.sh "$file"
    fi
done

echo "Release process completed successfully!"
