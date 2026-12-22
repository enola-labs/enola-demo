#!/bin/sh
# Install one enola release into $ENOLA_INSTALL_DIR (default $HOME/.local/bin) and
# check its checksum. Linux and macOS runners only.
#
# usage: install-enola.sh [version]    version is like 0.5.10, or "latest" (default)
#
# The system check needs `requests` relations, the lost-caller finding and
# annotations on the call a coverage finding names, so the release must include
# enola #814 and the fixes for #840 to #844.
set -eu

VERSION="${1:-latest}"
case "$(uname -s)" in
  Linux) OS=linux ;;
  Darwin) OS=darwin ;;
  *) echo "unsupported OS: $(uname -s)" >&2; exit 1 ;;
esac
case "$(uname -m)" in
  x86_64) ARCH=amd64 ;;
  arm64 | aarch64) ARCH=arm64 ;;
  *) echo "unsupported arch: $(uname -m)" >&2; exit 1 ;;
esac

if [ "$VERSION" = latest ]; then
  auth=""
  if [ -n "${GITHUB_TOKEN:-}" ]; then auth="Authorization: Bearer $GITHUB_TOKEN"; fi
  VERSION="$(curl -fsSL ${auth:+-H "$auth"} https://api.github.com/repos/enola-labs/enola/releases/latest |
    grep '"tag_name"' | sed -E 's/.*"v([^"]+)".*/\1/')"
  [ -n "$VERSION" ] || { echo "could not resolve the latest enola release" >&2; exit 1; }
fi

BASE="enola-${VERSION}-${OS}-${ARCH}"
RELEASE="https://github.com/enola-labs/enola/releases/download/v${VERSION}"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

curl -fsSL -o "$TMP/$BASE.tar.gz" "$RELEASE/$BASE.tar.gz"
curl -fsSL -o "$TMP/$BASE.sha256" "$RELEASE/$BASE.sha256"
if command -v sha256sum >/dev/null 2>&1; then
  (cd "$TMP" && sha256sum -c "$BASE.sha256" >/dev/null)
else
  (cd "$TMP" && shasum -a 256 -c "$BASE.sha256" >/dev/null)
fi
tar xzf "$TMP/$BASE.tar.gz" -C "$TMP"

DIR="${ENOLA_INSTALL_DIR:-$HOME/.local/bin}"
mkdir -p "$DIR"
install -m 755 "$TMP/$BASE" "$DIR/enola"
echo "enola v${VERSION} installed to $DIR/enola"
if [ -n "${GITHUB_PATH:-}" ]; then echo "$DIR" >> "$GITHUB_PATH"; fi
