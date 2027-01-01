#!/usr/bin/env bash
# Only the disposable namespace gets address changes. Run as the sandbox user.
set -euo pipefail
test "$(id -u)" != 0
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
go test -race -c -o "$work/dispatch.test" .
unshare --user --map-root-user --net -- bash -eu -c '
    ip link set lo up
    ip addr add 192.0.2.7/32 dev lo
    ip addr add 192.0.2.8/32 dev lo
    exec "$1" -test.v -test.run "^TestIsolatedPageDispatch$" -isolated-pages
' sandbox "$work/dispatch.test"
