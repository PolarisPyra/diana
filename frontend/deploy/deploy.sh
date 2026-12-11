#!/usr/bin/env bash
# Build Cozynet here and ship it to the VPS as a new release.
#
#   deploy/deploy.sh               build, upload, switch, restart, health-check
#   deploy/deploy.sh --rollback    switch back to the previous release
#
# Settings (environment variables):
#   HOST=vultr          ssh host
#   APP=/opt/cozynet    app dir on the host (releases/, current -> releases/<id>)
#   KEEP=5              releases to keep
#   ALLOW_DIRTY=1       deploy with uncommitted changes
#
# The browser bundle bakes in CDN_URL and TURNSTILE_SITE_KEY at build time;
# put them in .env.production.local (gitignored). Server secrets live only in
# /etc/cozynet/cozynet.env on the host.
set -euo pipefail

HOST=${HOST:-vultr}
APP=${APP:-/opt/cozynet}
KEEP=${KEEP:-5}
SERVICE=cozynet

cd "$(dirname "$0")/.."

remote() { ssh "$HOST" "$@"; }

health() {
	# An unauthenticated /api/ answers 401 when the server is up.
	remote 'for i in $(seq 1 20); do
		code=$(curl -s -o /dev/null -w "%{http_code}" http://127.0.0.1:3000/api/ || true)
		[ "$code" = 401 ] && exit 0
		sleep 0.5
	done
	exit 1'
}

switch_to() {
	local rel=$1
	remote "set -e; cd $APP && ln -sfn releases/$rel current.new && mv -T current.new current && sudo -n systemctl restart $SERVICE"
}

if [ "${1:-}" = --rollback ]; then
	cur=$(remote "basename \$(readlink $APP/current)")
	prev=$(remote "ls -1 $APP/releases | sort | grep -B1 -x '$cur' | head -n1")
	if [ -z "$prev" ] || [ "$prev" = "$cur" ]; then
		echo "no release before $cur" >&2
		exit 1
	fi
	echo "Rolling back $cur -> $prev"
	switch_to "$prev"
	health && echo "OK: running $prev" || { echo "health check failed on $prev" >&2; exit 1; }
	exit 0
fi

if [ -z "${ALLOW_DIRTY:-}" ] && [ -n "$(git status --porcelain)" ]; then
	echo "working tree has uncommitted changes (ALLOW_DIRTY=1 to override)" >&2
	exit 1
fi
[ -f .env.production.local ] || { echo "missing .env.production.local (CDN_URL, TURNSTILE_SITE_KEY)" >&2; exit 1; }

rel=$(date -u +%Y%m%d-%H%M%S)-$(git rev-parse --short HEAD)
echo "Building $rel"
pnpm install --frozen-lockfile
pnpm build

echo "Uploading to $HOST:$APP/releases/$rel"
remote "mkdir -p $APP/releases/$rel"
tar czf - dist build package.json pnpm-lock.yaml | remote "tar xzf - -C $APP/releases/$rel"
remote "cd $APP/releases/$rel && pnpm install --prod --frozen-lockfile --reporter=silent"

prev=$(remote "readlink $APP/current 2>/dev/null | xargs -r basename" || true)
switch_to "$rel"
if health; then
	echo "OK: running $rel"
else
	echo "health check failed on $rel" >&2
	remote "sudo -n journalctl -u $SERVICE -n 30 --no-pager" >&2 || true
	if [ -n "$prev" ]; then
		echo "rolling back to $prev" >&2
		switch_to "$prev"
	fi
	exit 1
fi

# Keep the newest KEEP releases, never the one in use.
remote "cd $APP/releases && ls -1 | sort -r | tail -n +$((KEEP + 1)) | grep -vx '$rel' | xargs -r rm -rf --"
