#!/bin/sh
set -eu

case "$(uname -s):$(uname -m)" in
	Linux:x86_64) ;;
	*)
		echo "NTgCalls installer supports Linux x86_64 only." >&2
		exit 1
		;;
esac

for command in curl sha256sum unzip; do
	if ! command -v "$command" >/dev/null 2>&1; then
		echo "Required command not found: $command" >&2
		exit 1
	fi
done

version=3.0.7
checksum=817bf6e070d96117ed3d9e96f61be1f922e699104ed9ab47a59e3b22dc1d2d6a
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
directory="$root/.deps/ntgcalls"
archive="$root/.deps/ntgcalls-$version.zip"

mkdir -p "$directory"
curl -fsSL \
	"https://github.com/pytgcalls/ntgcalls/releases/download/v$version/ntgcalls.linux-x86_64-shared_libs.zip" \
	-o "$archive"
printf '%s  %s\n' "$checksum" "$archive" | sha256sum -c -
unzip -oq "$archive" -d "$directory"
rm -f -- "$archive"
printf 'Installed NTgCalls %s at %s\n' "$version" "$directory"
