#!/usr/bin/env bash
# Uso: bash deploy/backup.sh DIRETORIO_EXTERNO IMPRESSAO_DIGITAL_GPG
set -euo pipefail
umask 077
dest=$(realpath -e "${1:?Indique o diretório de destino}")
key=${2:?Indique a impressão digital da chave pública}
[[ -d $dest && -w $dest && $key =~ ^[[:xdigit:]]{40}$ ]] || exit 1
gpg --batch --list-keys "$key" >/dev/null
cd "$(dirname "$0")/.."
export COMPOSE_FILE=deploy/compose.yaml
app=$(docker compose ps --status running -q app)
[[ -n $app && $app != *$'\n'* ]] || { echo 'Esperada uma instância em execução.' >&2; exit 1; }
exec 9<deploy/backup.sh
flock -n 9 || { echo 'Backup em andamento.' >&2; exit 1; }
work=$(mktemp -d)
stopped=no
partial=''
cleanup() {
  rm -rf -- "$work"
  if [[ -n $partial ]]; then rm -f -- "$partial"; fi
  if [[ $stopped == yes ]]; then docker start "$app" >/dev/null; fi
}
trap cleanup EXIT

stopped=yes
docker stop "$app" >/dev/null
docker compose exec -T db pg_dump -U diaurio -Fc diaurio > "$work/banco.dump"
docker run --rm --network none --volumes-from "$app:ro" --entrypoint tar \
  "$(docker inspect -f '{{.Image}}' "$app")" -C /fotos -cf - . > "$work/fotos.tar"
docker start "$app" >/dev/null
stopped=no

partial=$(mktemp "$dest/.diaurio-XXXXXXXX")
tar -C "$work" -cf - banco.dump fotos.tar |
  gpg --batch --trust-model always --recipient "$key" --encrypt > "$partial"
file="$dest/diaurio-$(date -u +%Y%m%dT%H%M%SZ).tar.gpg"
[[ ! -e $file ]]
mv -- "$partial" "$file"
partial=''
echo "$file"
