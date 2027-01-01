#!/usr/bin/env bash
# Saves the database once a day. The file name is the day of the week (1 to 7),
# so a new backup replaces the one from seven days ago.
#
# Cron on the server:  15 3 * * *  $HOME/rumahku/backup.sh
# Restore:             gunzip -c backups/3.sql.gz | docker compose exec -T db psql -U postgres realestate
set -euo pipefail
cd "$(dirname "$0")"
umask 077
file=backups/$(date +%u).sql.gz
docker compose exec -T db pg_dump -U postgres --clean --if-exists realestate | gzip > "$file.part"
mv "$file.part" "$file" # a failed dump never replaces a good one
