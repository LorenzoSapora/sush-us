#!/usr/bin/env bash
# Daily rebuild for sush.us. Keeps the footer year, "N years" counts, repo
# totals, contribution graph and security.txt's Expires date current.
# Ploi → Server → Cron jobs (user ploi):
#     0 4 * * *  bash /home/ploi/sush.us/deploy/rebuild.sh >> /home/ploi/sush-rebuild.log 2>&1
set -euo pipefail

cd "$(dirname "$0")/.."
[ -f .env ] && set -a && . ./.env && set +a

echo "[$(date -u +%FT%TZ)] $(bin/sush build 2>&1 | tr '\n' ' ')"
