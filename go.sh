#!/usr/bin/env bash
# Run a go command here, or on a build machine over ssh if one is configured.
#   ./go.sh test ./...        ./go.sh test -run TestSmall ./brain        ./go.sh vet ./...
#   SYNC_BUNDLE=1 ./go.sh version    also copies the FlyWire bundle across (needed once)
# gofmt rewrites files, so run it as: ./go.sh fmt ./...   (formatted files are copied back)
# Build machine: $FLYCRAFT_BUILD, or the first line of ~/.config/flycraft/build-host, as user@host.
set -euo pipefail
cd "$(dirname "$0")"
CONF="${XDG_CONFIG_HOME:-$HOME/.config}/flycraft/build-host"
HOST="${FLYCRAFT_BUILD:-$(head -n1 "$CONF" 2>/dev/null || true)}"
DIR="${FLYCRAFT_BUILD_DIR:-build/flycraft}"
BUNDLE="${FLYCRAFT_BUNDLE_SRC:-$HOME/fly-brain-fpga/data/phase4_bundle}"
if [ -z "$HOST" ]; then
  export FLYCRAFT_BUNDLE="${FLYCRAFT_BUNDLE:-$HOME/flycraft-bundle}"
  exec nice -n 10 go "$@"
fi
if [ "${SYNC_BUNDLE:-0}" = 1 ]; then
  rsync -a --exclude='counts_*' --include='*.bin' --include='meta.json' --exclude='*' "$BUNDLE/" "$HOST:flycraft-bundle/"
fi
rsync -a --delete --exclude .git --exclude probes ./ "$HOST:$DIR/"
args=$(printf '%q ' "$@")
rc=0
ssh -o BatchMode=yes "$HOST" "cd $DIR && FLYCRAFT_BUNDLE=\$HOME/flycraft-bundle nice -n 10 /usr/local/go/bin/go $args" || rc=$?
case "${1:-}" in fmt|mod|get) rsync -a --include='*/' --include='*.go' --include='go.mod' --include='go.sum' --exclude='*' "$HOST:$DIR/" ./ ;; esac
exit $rc
