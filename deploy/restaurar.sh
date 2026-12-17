#!/usr/bin/env bash
# Uso: bash deploy/restaurar.sh ARQUIVO.tar.gpg PROJETO_NOVO
set -euo pipefail
umask 077
file=$(realpath -e "${1:?Indique o backup criptografado}")
project=${2:?Indique um projeto Compose novo}
[[ $project =~ ^[a-z0-9][a-z0-9_-]*$ && $project != diaurio ]] || exit 1
cd "$(dirname "$0")/.."
export COMPOSE_FILE=deploy/compose.yaml COMPOSE_PROJECT_NAME="$project"
export VAPID_EMAIL='' VAPID_PRIVATE_KEY='' PORT="${PORT:-18090}"
exec 9<deploy/restaurar.sh
flock -n 9 || { echo "Restauração em andamento." >&2; exit 1; }
: "${POSTGRES_PASSWORD:?Defina uma senha nova para a instalação isolada}"
volumes=$(docker volume ls -q)
containers=$(docker compose ps -aq)
if [[ -n $containers ]] || grep -Eq "^${project}_(dados|fotos)$" <<< "$volumes"; then
  echo 'Restauração recusada. Escolha um projeto sem contêineres nem volumes.' >&2
  exit 1
fi

work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
gpg --decrypt -- "$file" | tar -xf - -C "$work" banco.dump fotos.tar
docker compose build app
docker compose up --wait db
docker compose exec -T db pg_restore -U diaurio -d diaurio --single-transaction \
  --no-owner --no-privileges < "$work/banco.dump"
# Impedir a reativação de sessões, aparelhos e convites antigos.
docker compose exec -T db psql -X -v ON_ERROR_STOP=1 -U diaurio \
  -c 'DELETE FROM app.sessoes; DELETE FROM app.convites WHERE aceito_em IS NULL;'
docker compose run --rm --no-deps -T --entrypoint tar app -C /fotos -xf - < "$work/fotos.tar"
docker compose exec -T db psql -XAt -v ON_ERROR_STOP=1 -U diaurio \
  -c 'SELECT DISTINCT foto FROM app.caes WHERE foto IS NOT NULL' > "$work/fotos"
if [[ -s $work/fotos ]]; then
  if grep -Evq '^[0-9a-f]{64}\.jpg$' "$work/fotos"; then exit 1; fi
  sed -E 's/^([0-9a-f]+)\.jpg$/\1  \/fotos\/\1.jpg/' "$work/fotos" |
    docker compose run --rm --no-deps -T --entrypoint sha256sum app -c - >/dev/null
fi
docker compose up --wait app
echo "Restauração conferida em http://localhost:$PORT"
