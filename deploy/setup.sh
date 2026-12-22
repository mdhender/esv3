#!/usr/bin/env bash
# Prepare a droplet once. Run as root: ./setup.sh <domain> [port]
set -euo pipefail

domain=${1:?usage: setup.sh <domain> [port]}
port=${2:-8000}
here=$(cd "$(dirname "$0")" && pwd)

command -v rsync >/dev/null || { apt-get update && apt-get install -y rsync; }

id esv3 >/dev/null 2>&1 || useradd --system --home-dir /opt/esv3 --shell /usr/sbin/nologin esv3
install -d /opt/esv3 /opt/esv3/public
install -d -o esv3 -g esv3 -m 750 /opt/esv3/storage /opt/esv3/backups

if [ ! -f /opt/esv3/.env ]; then
    install -o root -g esv3 -m 640 /dev/null /opt/esv3/.env
    cat > /opt/esv3/.env <<ENV
APP_NAME="Epimethean Skies"
APP_ENV=production
APP_DEBUG=false
APP_KEY=base64:$(head -c 32 /dev/urandom | base64)
APP_URL=https://$domain
SERVER_HOST=127.0.0.1
SERVER_PORT=$port
LOG_CHANNEL=stderr
LOG_LEVEL=info
DATABASE_URL=sqlite:storage/database.sqlite
SESSION_DRIVER=database
CACHE_STORE=database
QUEUE_CONNECTION=database
MAIL_MAILER=log
ENV
fi

install -m 644 "$here/esv3.service" /etc/systemd/system/esv3.service
systemctl daemon-reload
systemctl enable esv3
