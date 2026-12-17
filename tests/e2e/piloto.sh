#!/usr/bin/env bash
set -euo pipefail
umask 077
cd "$(dirname "$0")/../.."
node -e "require('playwright-core');require('axe-core')"
work=$(mktemp -d)
source_project="diaurio-piloto-$(openssl rand -hex 8)"
target="$source_project-copia"
export PILOT_DIR="$work" GNUPGHOME="$work/gpg" COMPOSE_FILE=deploy/compose.yaml
export COMPOSE_PROJECT_NAME="$source_project" VAPID_EMAIL='' VAPID_PRIVATE_KEY=''
export PORT=${PILOT_PORT:-18089}
export BASE_URL="http://localhost:$PORT"
POSTGRES_PASSWORD=$(openssl rand -hex 24)
export POSTGRES_PASSWORD
cleanup() {
  docker compose -p "$target" down -v || true
  docker compose -p "$source_project" down -v || true
  gpgconf --kill gpg-agent || true
  rm -rf -- "$work"
}
trap cleanup EXIT
mkdir "$GNUPGHOME"
gpg --batch --pinentry-mode loopback --passphrase '' --quick-generate-key \
  'Ensaio <ensaio@example.org>' rsa2048 encr 1d
key=$(gpg --with-colons --list-keys | awk -F: '/^fpr/{print $10; exit}')
docker compose up --build --wait
node tests/e2e/instalacao.cjs
node tests/e2e/familia.cjs
file=$(bash deploy/backup.sh "$work" "$key")
curl --retry-connrefused --retry 10 --retry-delay 1 -fsS "$BASE_URL/healthz"
export PORT=${RESTORE_PORT:-18090}
POSTGRES_PASSWORD=$(openssl rand -hex 24)
bash deploy/restaurar.sh "$file" "$target"
if bash deploy/restaurar.sh "$file" "$target"; then
  echo 'A restauração aceitou um destino em uso.' >&2
  exit 1
fi
test "$(docker compose -p "$target" exec -T db psql -U diaurio -XAtc 'SELECT count(*) FROM app.sessoes')" = 0
python3 tests/e2e/comparar.py
