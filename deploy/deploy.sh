#!/usr/bin/env bash
# Build sush.us on the server. Ploi → Site → Repository → Deploy script:
#
#     cd /home/sush-eptyr/sush.us
#     git pull origin master
#     bash deploy/deploy.sh
#
set -euo pipefail

cd "$(dirname "$0")/.."
export PATH="/usr/local/go/bin:$PATH"
[ -f .env ] && set -a && . ./.env && set +a   # GITHUB_TOKEN etc., never in git

# Compile the generator once per deploy; the daily cron reuses the binary.
go build -trimpath -o bin/sush ./cmd/sush
bin/sush build

echo "Deployed $(git rev-parse --short HEAD)"
