#!/bin/sh
# publish_homebrew.sh — push the rendered formula into the Homebrew tap.
#
# Usage: publish_homebrew.sh <tag> <packaged-dir> <tap-checkout-dir>
#   <packaged-dir>     the render.sh output (contains alicante.rb)
#   <tap-checkout-dir> a fresh clone of github.com/aam9063/homebrew-tap
#
# Commits the formula into the tap's Formula/ directory and pushes it. The
# remote URL of the clone already carries the token release.yml cloned with.
set -eu

TAG="${1:?usage: publish_homebrew.sh <tag> <packaged-dir> <tap-dir>}"
PACKAGED="${2:?usage: publish_homebrew.sh <tag> <packaged-dir> <tap-dir>}"
TAP="${3:?usage: publish_homebrew.sh <tag> <packaged-dir> <tap-dir>}"

formula="${PACKAGED}/alicante.rb"
tap_formula_dir="${TAP}/Formula"

if [ ! -f "$formula" ]; then
  echo "publish_homebrew.sh: ${formula} not found (run render.sh first)" >&2
  exit 2
fi
if [ ! -d "$TAP/.git" ]; then
  echo "publish_homebrew.sh: ${TAP} is not a git checkout of the tap" >&2
  exit 2
fi

mkdir -p "$tap_formula_dir"
cp "$formula" "$tap_formula_dir/alicante.rb"

if git -C "$TAP" diff --quiet && [ -z "$(git -C "$TAP" status --porcelain)" ]; then
  echo "publish_homebrew.sh: the tap already carries the formula for ${TAG}; nothing to publish"
  exit 0
fi

git -C "$TAP" config user.name "alicante-cli release bot"
git -C "$TAP" config user.email "noreply@users.noreply.github.com"
git -C "$TAP" add Formula/alicante.rb
git -C "$TAP" commit -m "alicante-cli ${TAG}"
git -C "$TAP" push origin HEAD

echo "publish_homebrew.sh: pushed Formula/alicante.rb for ${TAG}"
