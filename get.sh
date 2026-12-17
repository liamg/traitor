#!/bin/sh
# Download the correct traitor release binary for this machine into ./traitor.
#
#   curl -sfL https://raw.githubusercontent.com/liamg/traitor/main/get.sh | sh
#
# ...then run it with ./traitor
set -e

REPO="liamg/traitor"
OUT="traitor"

arch=$(uname -m)
case "$arch" in
	x86_64 | amd64) target="amd64" ;;
	aarch64 | arm64) target="arm64" ;;
	i386 | i486 | i586 | i686) target="386" ;;
	armv* | arm) target="arm" ;;
	riscv64) target="riscv64" ;;
	*)
		echo "unsupported architecture: $arch" >&2
		echo "grab a binary manually from https://github.com/$REPO/releases" >&2
		exit 1
		;;
esac

url="https://github.com/$REPO/releases/latest/download/traitor-$target"
echo "Downloading traitor ($target) from $url ..."

if command -v curl >/dev/null 2>&1; then
	curl -sfL "$url" -o "$OUT"
elif command -v wget >/dev/null 2>&1; then
	wget -qO "$OUT" "$url"
else
	echo "need curl or wget to download traitor" >&2
	exit 1
fi

chmod +x "$OUT"
echo "Saved ./$OUT - run it with: ./$OUT"
