#!/usr/bin/env bash
set -euo pipefail

root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
vite="$root/decky-plugin/node_modules/vite/bin/vite.js"
if [[ ! -f "$vite" ]]; then
    echo "Install frontend dependencies in decky-plugin before running dev." >&2
    exit 1
fi

runtime="$(mktemp -d /tmp/deckmate-dev.XXXXXXXX)"
core_pid=""
vite_pid=""
cleanup() {
    if [[ -n "$vite_pid" ]]; then
        kill "$vite_pid" 2>/dev/null || true
        wait "$vite_pid" 2>/dev/null || true
    fi
    if [[ -n "$core_pid" ]]; then
        kill "$core_pid" 2>/dev/null || true
        wait "$core_pid" 2>/dev/null || true
    fi
    rm -f -- "$runtime/core.sock" "$runtime/deckmate-core"
    rmdir -- "$runtime"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

(cd "$root/backend" && go build -o "$runtime/deckmate-core" ./cmd/deckmate-core)
export DECKMATE_SOCKET="$runtime/core.sock"
"$runtime/deckmate-core" -socket "$DECKMATE_SOCKET" &
core_pid=$!
for (( attempt = 0; attempt < 50; attempt++ )); do
    [[ -S "$DECKMATE_SOCKET" ]] && break
    kill -0 "$core_pid" 2>/dev/null || break
    sleep 0.1
done
if [[ ! -S "$DECKMATE_SOCKET" ]]; then
    echo "DeckMate Core did not start." >&2
    exit 1
fi

cd "$root/decky-plugin"
node "$vite" &
vite_pid=$!
wait "$vite_pid"
