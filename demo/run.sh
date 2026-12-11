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
sleep 4
echo "demo running: http://localhost:9712/metrics  /docs  /metrics.json"
