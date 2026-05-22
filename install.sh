#!/bin/sh
set -e

REPO="dawitlabs/claude-report"
BIN="claude-report"

# Detect OS and arch
OS="$(uname -s)"
ARCH="$(uname -m)"

case "$OS" in
  Linux)  os="linux" ;;
  Darwin) os="darwin" ;;
  *)      echo "Unsupported OS: $OS" >&2; exit 1 ;;
esac

case "$ARCH" in
  x86_64)          arch="amd64" ;;
  aarch64 | arm64) arch="arm64" ;;
  *)               echo "Unsupported arch: $ARCH" >&2; exit 1 ;;
esac

# Get latest release tag
TAG=$(curl -fsSL "https://api.github.com/repos/$REPO/releases/latest" \
  | grep '"tag_name"' | head -1 | sed 's/.*"tag_name": *"\([^"]*\)".*/\1/')

if [ -z "$TAG" ]; then
  echo "Could not determine latest release" >&2
  exit 1
fi

FILE="${BIN}-${os}-${arch}"
URL="https://github.com/${REPO}/releases/download/${TAG}/${FILE}"

echo "Installing $BIN $TAG ($os/$arch)..."

# Download
TMP=$(mktemp)
curl -fsSL "$URL" -o "$TMP"
chmod +x "$TMP"

# Install to /usr/local/bin if writable, else ~/bin
if [ -w /usr/local/bin ]; then
  mv "$TMP" "/usr/local/bin/$BIN"
  echo "Installed to /usr/local/bin/$BIN"
else
  mkdir -p "$HOME/bin"
  mv "$TMP" "$HOME/bin/$BIN"
  echo "Installed to $HOME/bin/$BIN"
  echo "Make sure $HOME/bin is in your PATH."
fi

echo "Done. Run: $BIN"
