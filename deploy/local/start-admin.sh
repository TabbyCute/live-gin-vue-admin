#!/bin/sh
set -eu
base=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
cd "$base"
if [ "$(curl -fsS --max-time 2 http://127.0.0.1:11002/api/health 2>/dev/null || true)" = '"ok"' ]; then
  echo "管理后台已在 http://127.0.0.1:11002/ 运行"
  exit 0
fi
# Local containers have persistent data. External deployments can start the Go binary directly.
if command -v docker >/dev/null 2>&1; then
  local_im=false
  containers="live-gin-vue-admin-postgres"
  if awk '/^im:/{section=1;next} /^[^ #]/{section=0} section && $1=="enabled:" {if ($2=="true") enabled=1} END{exit !enabled}' server/config.yaml; then
    local_im=true
    containers="$containers mongo redis etcd kafka minio openim-server-local"
    if awk '/^im:/{section=1;next} /^[^ #]/{section=0} section && $1=="monitor-origin:" && $2 ~ /127\.0\.0\.1/ {found=1} END{exit !found}' server/config.yaml; then
      containers="$containers gva-im-monitor-prometheus-1 gva-im-monitor-grafana-1"
    fi
  fi
  for name in $containers; do
    state=$(docker inspect --format '{{.State.Status}}' "$name" 2>/dev/null || true)
    if [ "$state" = exited ] || [ "$state" = created ]; then docker start "$name" >/dev/null; fi
  done
  if [ "$local_im" = true ] && docker inspect openim-server-local >/dev/null 2>&1; then
    attempts=0
    until curl --silent --fail --max-time 2 --output /dev/null http://127.0.0.1:10002/third/prometheus; do
      attempts=$((attempts+1)); [ "$attempts" -lt 90 ] || { echo "OpenIM Server did not become ready" >&2; exit 1; }
      sleep 1
    done
  fi
fi
if [ ! -d web/node_modules ]; then pnpm --dir web install; fi
pnpm --dir web run build
cd server
go build -o gva .
export GIN_MODE=release
exec ./gva -c config.yaml
