#!/usr/bin/env bash
# Builds the images on this computer and starts them on the server over SSH.
# Building here matters: a server with 1 GB of memory cannot compile the project.
#
#   deploy/deploy.sh [ssh-host]     default host: vps-rumahku
set -euo pipefail
cd "$(dirname "$0")/.."
host=${1:-vps-rumahku}

echo "== Build"
# The label lets the cleanup below remove only old images of this project.
docker build --pull --label app=rumahku -t rumahku-api .
docker build --pull --label app=rumahku -t rumahku-web web

echo "== Copy to $host"
ssh "$host" 'mkdir -p rumahku/backups'
docker save rumahku-api rumahku-web | gzip | ssh "$host" 'gunzip | docker load'
scp -q deploy/docker-compose.yml deploy/backup.sh "$host":rumahku/

# The first run creates the secrets on the server itself, so they never pass through here.
address=$(ssh -G "$host" | awk '$1 == "hostname" { print $2 }')
[[ $address =~ ^[0-9.]+$ ]] && address=$address.sslip.io
ssh "$host" "cd rumahku && [ -f .env ] || (umask 077 && printf 'SITE_ADDRESS=%s\nDB_PASSWORD=%s\nJWT_KEY=%s\nGEMINI_API_KEY=\n' \
  '$address' \"\$(openssl rand -hex 24)\" \"\$(openssl rand -hex 32)\" > .env)"

echo "== Start"
ssh "$host" 'cd rumahku && docker compose up -d --remove-orphans && docker image prune -f --filter label=app=rumahku > /dev/null && docker compose ps'

echo "== Check https://$address"
curl --fail --silent --show-error --retry 10 --retry-delay 3 --retry-all-errors --output /dev/null "https://$address/api/property-type"
echo "OK"
