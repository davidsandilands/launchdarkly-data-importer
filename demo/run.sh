#!/usr/bin/env bash
# Start (or stop) the no-token demo: a fake LaunchDarkly API replaying fixtures,
# and the real exporter image pointed at it.
#   demo/run.sh        start
#   demo/run.sh stop   stop
set -euo pipefail
cd "$(dirname "$0")/.."

if [ "${1:-}" = "stop" ]; then
  docker rm -f ld-demo >/dev/null 2>&1 || true
  [ -f /tmp/ld-fakeld.pid ] && kill "$(cat /tmp/ld-fakeld.pid)" 2>/dev/null || true
  rm -f /tmp/ld-fakeld.pid
  # A fake API left over from an earlier run would hold the port.
  for pid in $(lsof -ti tcp:9799 -sTCP:LISTEN 2>/dev/null); do
    case "$(ps -p "$pid" -o command= 2>/dev/null)" in *fakeld*) kill "$pid" 2>/dev/null || true ;; esac
  done
  echo "demo stopped"; exit 0
fi

# Always build: layers are cached, and it stops the demo running a stale image.
docker build -q --build-arg PACKS=usage,chargeback -t ld-pack-exporter:dev . >/dev/null 2>&1

"$0" stop >/dev/null
go build -o /tmp/ld-fakeld ./demo/fakeld
/tmp/ld-fakeld -packs-dir packs >/tmp/ld-fakeld.log 2>&1 &
echo $! > /tmp/ld-fakeld.pid
sleep 1
docker run -d --name ld-demo -p 9712:9712 \
  -e LD_API_TOKEN=demo -e LD_BASE_URL=http://host.docker.internal:9799 \
  ld-pack-exporter:dev >/dev/null
# Wait until the first fetch has finished, so the first curl is never empty.
for _ in $(seq 1 30); do
  curl -s -m 2 localhost:9712/metrics 2>/dev/null | grep -q '^launchdarkly_chargeback_clientside_mau_by_application{' && break
  sleep 1
done
curl -s -m 2 localhost:9712/metrics | grep -q '^launchdarkly_chargeback_clientside_mau_by_application{' || { echo "demo failed to serve metrics; see: docker logs ld-demo and /tmp/ld-fakeld.log" >&2; exit 1; }
echo "demo running: http://localhost:9712/metrics  /docs  /metrics.json"
