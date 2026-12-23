#!/usr/bin/env bash
set -euo pipefail

container=$(docker run --detach --publish 127.0.0.1::3000 \
  --env BARK_ENABLED=true --env BARK_DEVICE_KEY=smoke-test "$1")

cleanup() {
  if [[ "$1" != 0 ]]; then
    docker logs "$container" >&2 || true
  fi
  docker rm --force "$container" >/dev/null
}
trap 'cleanup "$?"' EXIT

address=$(docker port "$container" 3000/tcp)
curl --fail --silent --show-error --retry 15 --retry-all-errors --retry-delay 1 \
  --max-time 2 "http://$address/health" | jq -e '.status == "healthy"'
