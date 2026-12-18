#!/usr/bin/env bash
# Builds the release binary, runs it from an empty folder outside the repo,
# and checks that it serves the health route and a built asset.
set -euo pipefail

cd "$(dirname "$0")/.."

APP="${APP:-makkas}"
scripts/build.sh

run_dir="$(mktemp -d)"
pid=""
cleanup() {
    if [[ -n "$pid" ]]; then
        kill "$pid" 2>/dev/null || true
        wait "$pid" 2>/dev/null || true
    fi
    rm -rf "$run_dir"
}
trap cleanup EXIT

cp "dist/${APP}" "$run_dir/"
cd "$run_dir"

port="$(python3 -c 'import socket; s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])')"
base="http://127.0.0.1:${port}"

env -u MAKKAS_DATA_DIR SERVER_PORT="$port" "./${APP}" &
pid=$!

for _ in $(seq 1 50); do
    if curl --silent --fail --output /dev/null "${base}/up"; then
        break
    fi
    if ! kill -0 "$pid" 2>/dev/null; then
        echo "FAIL: ${APP} exited before serving" >&2
        exit 1
    fi
    sleep 0.2
done

curl --silent --fail --output /dev/null "${base}/up" || { echo "FAIL: GET /up" >&2; exit 1; }

# laravel-vite-plugin writes build/manifest.json; plain Vite writes build/.vite/manifest.json.
manifest="data/public/build/manifest.json"
[[ -f "$manifest" ]] || manifest="data/public/build/.vite/manifest.json"
[[ -f "$manifest" ]] || { echo "FAIL: no Vite manifest under data/public/build" >&2; exit 1; }
asset="$(python3 -c 'import json, sys; print(next(iter(json.load(open(sys.argv[1])).values()))["file"])' "$manifest")"
curl --silent --fail --output /dev/null "${base}/build/${asset}" || { echo "FAIL: GET /build/${asset}" >&2; exit 1; }

lsof -nP -a -p "$pid" -iTCP -sTCP:LISTEN | grep -q "127.0.0.1:${port}" || { echo "FAIL: not listening on 127.0.0.1 only" >&2; exit 1; }
[[ "$(stat -f '%Lp' data/.env)" == "600" ]] || { echo "FAIL: data/.env is not mode 600" >&2; exit 1; }
[[ -f data/storage/database.sqlite ]] || { echo "FAIL: data/storage/database.sqlite is missing" >&2; exit 1; }

kill "$pid"
wait "$pid" 2>/dev/null || true
pid=""

# Commands that do not serve leave a fresh data directory unmigrated.
MAKKAS_DATA_DIR="$run_dir/idle" "./${APP}" version >/dev/null
status="$(MAKKAS_DATA_DIR="$run_dir/idle" "./${APP}" migrate:status)"
grep -q "pending" <<<"$status" || { echo "FAIL: migrate:status lists no pending migration" >&2; exit 1; }
if grep -v "pending" <<<"$status" | grep -q "_table"; then
    echo "FAIL: version or migrate:status migrated the data directory" >&2
    exit 1
fi

# Every spelling of serve migrates a fresh data directory before serving.
serves_home() {
    local name="$1"
    shift
    MAKKAS_DATA_DIR="$run_dir/$name" "./${APP}" "$@" &
    pid=$!
    for _ in $(seq 1 50); do
        curl --silent --fail --output /dev/null "${base}/up" && break
        kill -0 "$pid" 2>/dev/null || { echo "FAIL: ${APP} $* exited before serving" >&2; exit 1; }
        sleep 0.2
    done
    curl --silent --fail --output /dev/null "${base}/" || { echo "FAIL: GET / after ${APP} $*" >&2; exit 1; }
    kill "$pid"
    wait "$pid" 2>/dev/null || true
    pid=""
}
SERVER_PORT="$port" serves_home serve-command serve
serves_home port-option --port "$port"

echo "OK: ${APP} serves /up and /build/${asset} from ${run_dir}"
