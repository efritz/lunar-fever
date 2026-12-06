#!/usr/bin/env bash
# purpose: Build a release, write its manifest, and upload every file.
# usage:   AUTH_PASSWORD=... RELEASE_SIGNING_KEY=... RELEASE_PUBLIC_KEYS=... ./scripts/release.sh
#
# Needs jq and curl. The upload publishes to lunarfever.com. The manifest holds the SHA-256
# of each file and is signed (manifest.json.sig) by RELEASE_SIGNING_KEY, which must be a key
# that RELEASE_PUBLIC_KEYS, the keys the binaries trust, holds the public half of.

set -eu -o pipefail
cd "$(dirname "${BASH_SOURCE[0]}")"

if [[ -z "${RELEASE_SIGNING_KEY:-}" ]]; then
    echo "release.sh: RELEASE_SIGNING_KEY is not set, and an unsigned release is refused by every game that holds a public key." >&2
    exit 1
fi

SCRATCH_DIR=$(mktemp -d)
echo "Using scratch directory: $SCRATCH_DIR"
mkdir -p "$SCRATCH_DIR"
trap 'rm -rf "$SCRATCH_DIR"' EXIT

# The binaries and the manifest name the release the same, so it is decided once, here.
VERSION="$(git describe --tags --always --dirty)"
# The time is what a game compares, and must be the same in the binaries and the manifest.
RELEASE_TIME="$(date +%s)"
export VERSION RELEASE_TIME
echo "Releasing $VERSION ($RELEASE_TIME)"

echo "Running build script..."
./release-build.sh "$SCRATCH_DIR"

echo "Generating manifest.json..."
# The manifest names every file and holds the checksum of each binary, which is what a game
# verifies the download by, since the manifest is signed and the .sum256 files are not.
SUMS="$(for sum in "$SCRATCH_DIR"/*.sum256; do
    jq -n --arg name "$(basename "$sum" .sum256)" --arg sum "$(tr -d '[:space:]' < "$sum")" '{($name): $sum}'
done | jq -s 'add')"
TEMP_MANIFEST=$(mktemp)
ls -1 "$SCRATCH_DIR" | jq -R -s --arg version "$VERSION" --argjson released "$RELEASE_TIME" --argjson sums "$SUMS" 'split("\n") | map(select(length > 0)) | {version: $version, released: $released, files: ., sums: $sums}' > "$TEMP_MANIFEST"
mv "$TEMP_MANIFEST" "$SCRATCH_DIR/manifest.json"

echo "Signing manifest.json..."
(./go.sh run ./cmd/relsign sign "$SCRATCH_DIR/manifest.json")
# A key that is not one the binaries trust would publish a release that no game takes.
(./go.sh run ./cmd/relsign verify "$SCRATCH_DIR/manifest.json")

# The manifest goes last, so that a release that stops midway leaves the old manifest in place,
# and the signature just before it: it is of the manifest, which is not yet the one served.
for file in "$SCRATCH_DIR"/*; do
    case "$(basename "$file")" in
        manifest.json | manifest.json.sig) continue ;;
    esac
    ./release-upload.sh "$file"
done
./release-upload.sh "$SCRATCH_DIR/manifest.json.sig"
./release-upload.sh "$SCRATCH_DIR/manifest.json"

echo "Release process completed successfully!"
