#!/bin/sh
# publish_scoop.sh — push the rendered manifest into the Scoop bucket.
#
# Usage: publish_scoop.sh <tag> <packaged-dir> <bucket-checkout-dir>
#   <packaged-dir>      the render.sh output (contains alicante.json)
#   <bucket-checkout-dir> a fresh clone of github.com/aam9063/scoop-bucket
#
# Commits the manifest into the bucket's bucket/ directory and pushes it. The
# remote URL of the clone already carries the token release.yml cloned with.
set -eu

TAG="${1:?usage: publish_scoop.sh <tag> <packaged-dir> <bucket-dir>}"
PACKAGED="${2:?usage: publish_scoop.sh <tag> <packaged-dir> <bucket-dir>}"
BUCKET="${3:?usage: publish_scoop.sh <tag> <packaged-dir> <bucket-dir>}"

manifest="${PACKAGED}/alicante.json"
bucket_dir="${BUCKET}/bucket"

if [ ! -f "$manifest" ]; then
  echo "publish_scoop.sh: ${manifest} not found (run render.sh first)" >&2
  exit 2
fi
if [ ! -d "$BUCKET/.git" ]; then
  echo "publish_scoop.sh: ${BUCKET} is not a git checkout of the bucket" >&2
  exit 2
fi

mkdir -p "$bucket_dir"
cp "$manifest" "$bucket_dir/alicante.json"

if git -C "$BUCKET" diff --quiet && [ -z "$(git -C "$BUCKET" status --porcelain)" ]; then
  echo "publish_scoop.sh: the bucket already carries the manifest for ${TAG}; nothing to publish"
  exit 0
fi

git -C "$BUCKET" config user.name "alicante-cli release bot"
git -C "$BUCKET" config user.email "noreply@users.noreply.github.com"
git -C "$BUCKET" add bucket/alicante.json
git -C "$BUCKET" commit -m "alicante-cli ${TAG}"
git -C "$BUCKET" push origin HEAD

echo "publish_scoop.sh: pushed bucket/alicante.json for ${TAG}"
