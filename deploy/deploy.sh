#!/usr/bin/env bash
# Build this checkout and release it: deploy/deploy.sh <ssh-host>
# The SSH user must be root or have passwordless sudo.
set -euo pipefail

host=${1:?usage: deploy/deploy.sh <ssh-host>}
cd "$(dirname "$0")/.."

release=$(mktemp -d)
trap 'rm -rf "$release"' EXIT

npm run build
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o "$release/app" .
# public/hot would point visitors' browsers at the local Vite server.
rsync -a --exclude hot public "$release/"

ssh "$host" 'mkdir -p ~/esv3-release'
rsync -az --delete "$release/" "$host:esv3-release/"

ssh "$host" 'sudo bash -s' -- '"$HOME/esv3-release"' <<'REMOTE'
set -euo pipefail
release=$1
cd /opt/esv3

systemctl stop esv3
if [ -f storage/database.sqlite ]; then
    backup=backups/$(date +%Y%m%d-%H%M%S)
    install -d -o esv3 -g esv3 -m 750 "$backup"
    cp -p storage/database.sqlite* "$backup/"
fi

install -m 755 "$release/app" app
rsync -a --delete --chown=root:root --chmod=D755,F644 "$release/public/" public/
runuser -u esv3 -- ./app migrate --force
systemctl start esv3

port=$(sed -n 's/^SERVER_PORT=//p' .env)
host=$(sed -n 's#^APP_URL=https\{0,1\}://##p' .env)
curl -fsS --retry 10 --retry-connrefused --retry-delay 1 -o /dev/null -H "Host: $host" "http://127.0.0.1:$port/up"
echo "Released."
REMOTE
