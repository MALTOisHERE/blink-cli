#!/bin/sh
# Installs the latest blink-cli release for this machine's OS/arch.
# Usage: curl -fsSL https://raw.githubusercontent.com/MALTOisHERE/blink-cli/main/install.sh | sh
set -eu

REPO="MALTOisHERE/blink-cli"
INSTALL_DIR="${BLINK_INSTALL_DIR:-/usr/local/bin}"

os="$(uname -s)"
case "$os" in
	Linux) os=linux ;;
	Darwin) os=darwin ;;
	*)
		echo "error: unsupported OS '$os' - on Windows, use Scoop or download a release zip manually:" >&2
		echo "  https://github.com/${REPO}/releases/latest" >&2
		exit 1
		;;
esac

arch="$(uname -m)"
case "$arch" in
	x86_64 | amd64) arch=amd64 ;;
	arm64 | aarch64) arch=arm64 ;;
	*)
		echo "error: unsupported architecture '$arch'" >&2
		exit 1
		;;
esac

version="$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" | grep -m1 '"tag_name"' | cut -d '"' -f4)"
if [ -z "$version" ]; then
	echo "error: couldn't determine the latest release version" >&2
	exit 1
fi
version_num="${version#v}"

archive="blink-cli_${version_num}_${os}_${arch}.tar.gz"
url="https://github.com/${REPO}/releases/download/${version}/${archive}"

tmpdir="$(mktemp -d)"
trap 'rm -rf "$tmpdir"' EXIT

echo "Downloading blink-cli ${version} for ${os}/${arch}..."
curl -fsSL "$url" -o "$tmpdir/$archive"
tar -xzf "$tmpdir/$archive" -C "$tmpdir" blink

if [ -w "$INSTALL_DIR" ]; then
	mv "$tmpdir/blink" "$INSTALL_DIR/blink"
else
	echo "Installing to $INSTALL_DIR requires sudo:"
	sudo mv "$tmpdir/blink" "$INSTALL_DIR/blink"
fi
chmod +x "$INSTALL_DIR/blink"

echo "Installed: $("$INSTALL_DIR/blink" version)"
echo "Run 'blink --help' to get started."
