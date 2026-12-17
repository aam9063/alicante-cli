#!/bin/sh
# render.sh — render the packaging templates with the version of a release.
#
# Usage: render.sh <tag> <destdir>
#   <tag>      the release tag, e.g. v0.1.0 (the asset names embed it)
#   <destdir>  where the rendered files are written:
#                <destdir>/alicante.rb   (Homebrew formula)
#                <destdir>/alicante.json (Scoop manifest)
#
# It reads the checksums.txt of that release from the current directory
# (release.yml downloads it first) and replaces the placeholders of
# packaging/homebrew/Formula/alicante.rb.tmpl and packaging/scoop/alicante.json.tmpl.
#
# No network: everything comes from the local checksums.txt.
set -eu

TAG="${1:?usage: render.sh <tag> <destdir>}"
DEST="${2:?usage: render.sh <tag> <destdir>}"

here="$(cd "$(dirname "$0")" && pwd)"
checksums="checksums.txt"

if [ ! -f "$checksums" ]; then
  echo "render.sh: ${checksums} not found in the current directory (download it from the release first)" >&2
  exit 2
fi

# sha256 of one asset, from the "<sha256>  <filename>" lines of checksums.txt.
asset_hash() {
  file="$1"
  line="$(grep "  ${file}\$" "$checksums" || true)"
  if [ -z "$line" ]; then
    echo "render.sh: ${file} is missing from ${checksums}" >&2
    exit 1
  fi
  printf '%s\n' "$line" | awk '{print $1}'
}

version="${TAG#v}"

mkdir -p "$DEST"

render() {
  tmpl="$1"
  out="$2"
  sed \
    -e "s|<TAG>|${TAG}|g" \
    -e "s|<VERSION>|${version}|g" \
    -e "s|<SHA256_LINUX_AMD64>|$(asset_hash "alicante_${TAG}_linux_amd64.tar.gz")|g" \
    -e "s|<SHA256_LINUX_ARM64>|$(asset_hash "alicante_${TAG}_linux_arm64.tar.gz")|g" \
    -e "s|<SHA256_DARWIN_AMD64>|$(asset_hash "alicante_${TAG}_darwin_amd64.tar.gz")|g" \
    -e "s|<SHA256_DARWIN_ARM64>|$(asset_hash "alicante_${TAG}_darwin_arm64.tar.gz")|g" \
    -e "s|<SHA256_WINDOWS_AMD64>|$(asset_hash "alicante_${TAG}_windows_amd64.zip")|g" \
    -e "s|<SHA256_WINDOWS_ARM64>|$(asset_hash "alicante_${TAG}_windows_arm64.zip")|g" \
    "$tmpl" > "$out"
}

render "$here/homebrew/Formula/alicante.rb.tmpl" "$DEST/alicante.rb"
render "$here/scoop/alicante.json.tmpl" "$DEST/alicante.json"

echo "render.sh: wrote ${DEST}/alicante.rb and ${DEST}/alicante.json for ${TAG}"
