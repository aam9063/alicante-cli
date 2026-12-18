#!/bin/sh
# install.sh — install a released alicante-cli binary without a package manager.
#
# Usage: scripts/install.sh [--version vX.Y.Z] [--help]
#
#   --version vX.Y.Z  install that release instead of the latest one
#   --help            this message, no network
#
# What it does:
#   1. detects the OS (linux or darwin) and the architecture
#      (x86_64->amd64, arm64/aarch64->arm64)
#   2. resolves the release tag (the one given, or the latest via the
#      releases/latest redirect of GitHub)
#   3. downloads the matching archive and checksums.txt from
#      https://github.com/aam9063/alicante-cli/releases/download/<tag>/
#   4. verifies the archive sha256 against checksums.txt
#      (sha256sum, or shasum -a 256 on macOS)
#   5. installs the binary into ${ALICANTE_INSTALL_DIR:-$HOME/.local/bin}
#      with chmod +x, and prints the PATH hint
#
# Only --help and the argument validation work offline; everything else
# needs the network. Windows is not handled here: use the zip from the
# release page or Scoop (see README.md).
#
# Environment:
#   ALICANTE_INSTALL_DIR  install directory (default: $HOME/.local/bin)
set -eu

REPO_OWNER=aam9063
REPO_NAME=alicante-cli
DOWNLOAD_BASE="https://github.com/${REPO_OWNER}/${REPO_NAME}/releases/download"
LATEST_URL="https://github.com/${REPO_OWNER}/${REPO_NAME}/releases/latest"

usage() {
  cat <<EOF
install.sh — install a released alicante-cli binary

Usage:
  install.sh [--version vX.Y.Z]

Options:
  --version vX.Y.Z   install that exact release (default: the latest)
  --help             show this help and exit

Environment:
  ALICANTE_INSTALL_DIR   install directory (default: \$HOME/.local/bin)

Supported platforms: linux and macOS (darwin), amd64 and arm64.
EOF
}

die() {
  printf 'install.sh: %s\n' "$1" >&2
  exit 2
}

need_value() {
  # A flag that requires a value must not be the last argument.
  if [ "$#" -lt 2 ]; then
    die "$1 needs a value (e.g. --version v0.1.0)"
  fi
}

want=""
while [ "$#" -gt 0 ]; do
  case "$1" in
    --help|-h)
      usage
      exit 0
      ;;
    --version)
      need_value "$@"
      want="$2"
      shift 2
      ;;
    -*)
      die "unknown option: $1 (see --help)"
      ;;
    *)
      die "unexpected argument: $1 (see --help)"
      ;;
  esac
done

# --- OS and architecture ---------------------------------------------------

kernel="$(uname -s)"
machine="$(uname -m)"

case "$kernel" in
  Linux) os=linux ;;
  Darwin) os=darwin ;;
  *)
    die "unsupported OS: ${kernel}. Supported: linux, darwin. On Windows, take the zip from the release page or use Scoop (see README.md)"
    ;;
esac

case "$machine" in
  x86_64|amd64) arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
  *)
    die "unsupported architecture: ${machine}. Supported: amd64 (x86_64) and arm64 (aarch64)"
    ;;
esac

# --- Download tools --------------------------------------------------------

fetch() {
  # fetch <url> <output-file|-> : curl or wget, whichever exists. Any
  # transport failure (404, DNS, timeout) is a usage-level failure, not a
  # leaked curl/wget exit code: it dies with the documented exit 2.
  url="$1"
  out="$2"
  if command -v curl >/dev/null 2>&1; then
    if [ "$out" = "-" ]; then
      curl -fsSL "$url" || die "download failed (${url}): check the connection and that the release exists"
    else
      curl -fsSL -o "$out" "$url" || die "download failed (${url}): check the connection and that the release exists"
    fi
  elif command -v wget >/dev/null 2>&1; then
    if [ "$out" = "-" ]; then
      wget -qO- "$url" || die "download failed (${url}): check the connection and that the release exists"
    else
      wget -qO "$out" "$url" || die "download failed (${url}): check the connection and that the release exists"
    fi
  else
    die "neither curl nor wget is available to download ${url}"
  fi
}

verify() {
  # verify <checksums-file> <archive-file> <archive-name>
  checksums="$1"
  archive="$2"
  name="$3"
  expected="$(grep "  ${name}\$" "$checksums" | awk '{print $1}' || true)"
  if [ -z "$expected" ]; then
    die "${name} is missing from checksums.txt: refusing to install an unverified binary"
  fi
  # -c reads the "<sha256>  <filename>" form and checks the file it names in
  # the current directory, so the line must carry the basename of the file
  # that is actually on disk (the archive is kept as archive.tar.gz in the
  # work directory, while checksums.txt names the released asset).
  archive_file="$(basename "$archive")"
  printf '%s  %s\n' "$expected" "$archive_file" > "${work}/expected.sha256"
  if command -v sha256sum >/dev/null 2>&1; then
    (cd "$(dirname "$archive")" && sha256sum -c "${work}/expected.sha256" >/dev/null 2>&1) \
      || die "sha256 mismatch for ${name}: the download does not match checksums.txt"
  elif command -v shasum >/dev/null 2>&1; then
    (cd "$(dirname "$archive")" && shasum -a 256 -c "${work}/expected.sha256" >/dev/null 2>&1) \
      || die "sha256 mismatch for ${name}: the download does not match checksums.txt"
  else
    die "neither sha256sum nor shasum is available to verify the download"
  fi
}

# --- Resolve the tag -------------------------------------------------------

resolve_latest_tag() {
  # The releases/latest redirect ends in the tag: .../releases/tag/vX.Y.Z.
  # The character class of the sed keeps the whole tag, including a
  # pre-release suffix like -rc1 (v1.2.3-rc1 resolves as v1.2.3-rc1, not
  # v1.2.3).
  if command -v curl >/dev/null 2>&1; then
    # -L is what makes %{url_effective} the redirect target: without it the
    # requested URL is reported and the tag never resolves.
    curl -fsSLI -o /dev/null -w '%{url_effective}' "$LATEST_URL" 2>/dev/null || true
  else
    # wget prints the response headers of a --spider request on stderr.
    wget -S --spider "$LATEST_URL" 2>&1 || true
  fi | sed -n 's|.*releases/tag/\(v[0-9][0-9A-Za-z.-]*\).*|\1|p' | tail -n 1
}

# --- Tag to install --------------------------------------------------------

if [ -n "$want" ]; then
  case "$want" in
    v[0-9]*.[0-9]*.[0-9]*) tag="$want" ;;
    *) die "--version expects a tag like v0.1.0, got: ${want}" ;;
  esac
else
  tag="$(resolve_latest_tag)"
  if [ -z "$tag" ]; then
    die "could not resolve the latest release tag from ${LATEST_URL}"
  fi
fi

# --- Download and verify ---------------------------------------------------

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT INT TERM

archive_name="alicante_${tag}_${os}_${arch}.tar.gz"
archive_url="${DOWNLOAD_BASE}/${tag}/${archive_name}"

printf 'install.sh: downloading %s\n' "$archive_url"
fetch "$archive_url" "${work}/archive.tar.gz"
fetch "${DOWNLOAD_BASE}/${tag}/checksums.txt" "${work}/checksums.txt"

verify "${work}/checksums.txt" "${work}/archive.tar.gz" "$archive_name"

# --- Install ---------------------------------------------------------------

tar -xzf "${work}/archive.tar.gz" -C "$work" alicante

install_dir="${ALICANTE_INSTALL_DIR:-$HOME/.local/bin}"
mkdir -p "$install_dir"
mv "${work}/alicante" "${install_dir}/alicante"
chmod +x "${install_dir}/alicante"

printf 'install.sh: installed %s into %s\n' "$tag" "$install_dir"
case ":${PATH}:" in
  *":${install_dir}:"*) ;;
  *)
    printf 'install.sh: add it to your PATH, e.g. in your shell profile:\n'
    printf '  export PATH="%s:$PATH"\n' "$install_dir"
    ;;
esac
