#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
export COMPOSE_FILE=deploy/compose.yaml
export COMPOSE_PROJECT_NAME="diaurio-check-$$"
export PORT="${PORT:-18081}"
POSTGRES_PASSWORD=$(openssl rand -hex 24)
export POSTGRES_PASSWORD
cleanup() {
  if [ "$?" -ne 0 ]; then docker compose logs --tail 20 app db; fi
  docker compose --profile test down -v
}
trap cleanup EXIT
set -x

docker compose up --build --wait
url="http://127.0.0.1:$PORT/healthz"
test "$(curl -fsS "$url")" = '{"status":"ok"}'
docker compose restart app
docker compose up --wait
docker compose logs app
docker compose pause db
test "$(curl -sS -o /dev/null -w '%{http_code}' "$url")" = 503
docker compose unpause db
test "$(curl -fsS --retry 15 --retry-delay 1 "$url")" = '{"status":"ok"}'
docker compose run --build --rm test
