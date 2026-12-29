#!/bin/sh
set -eu

CDPATH= cd -P "$(dirname "$0")"
base=$(pwd -P)
arch=$(uname -m)

case "$arch" in
    x86_64|amd64) binary=ktv-server-linux-amd64 ;;
    i[3-6]86|x86) binary=ktv-server-linux-386 ;;
    aarch64|arm64) binary=ktv-server-linux-arm64 ;;
    armv7*|armv8l) binary=ktv-server-linux-armv7 ;;
    *)
        printf 'Unsupported Linux architecture: %s\n' "$arch" >&2
        exit 1
        ;;
esac

for server in "./$binary" "./build/$binary" ./ktv-server ./build/ktv-server; do
    [ ! -f "$server" ] || break
done
if [ ! -f "$server" ]; then
    printf 'KTV server executable not found. Put %s next to this script or in build/.\n' "$binary" >&2
    exit 1
fi

if [ -z "${WEB_DIR:-}" ]; then
    if [ -f "$base/web/index.html" ]; then
        WEB_DIR=$base/web
    else
        WEB_DIR=$base/build/web
    fi
fi
if [ ! -f "$WEB_DIR/index.html" ]; then
    printf 'KTV web resources not found at %s.\n' "$WEB_DIR" >&2
    exit 1
fi

export PORT="${PORT:-8086}"
export DATA_DIR="${DATA_DIR:-$base/data}"
export MV_DIR="${MV_DIR:-$base/mv}"
export MV_NET_DIR="${MV_NET_DIR:-$base/mv-net}"
export SINGER_DIR="${SINGER_DIR:-$base/singer}"
export WEB_DIR

if [ ! -x "$server" ]; then
    chmod +x "$server"
fi
printf 'KTV admin: http://localhost:%s/admin/\n' "$PORT"
exec "$server"
