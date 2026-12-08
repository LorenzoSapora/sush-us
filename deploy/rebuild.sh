#!/usr/bin/env bash
# Daily rebuild for sush.us. Keeps the footer year, "N years" counts, repo
# totals, contribution graph and security.txt's Expires date current.
# Ploi → Server → Cron jobs (user sush-eptyr, the site's system user):
#     0 2 * * *  bash /home/sush-eptyr/sush.us/deploy/rebuild.sh >> /home/sush-eptyr/sush-rebuild.log 2>&1
set -euo pipefail

cd "$(dirname "$0")/.."
[ -f .env ] && set -a && . ./.env && set +a

echo "[$(date -u +%FT%TZ)] $(bin/sush build 2>&1 | tr '\n' ' ')"
