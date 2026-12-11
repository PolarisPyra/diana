#!/usr/bin/env bash
# Build Diana here and ship it to the VPS as a new release.
#
#   deploy/deploy.sh                    build, upload, back up, migrate, restart, health-check
#   deploy/deploy.sh --rollback         switch back to the previous release
#   deploy/deploy.sh --status           show the current release and the ones kept
#   deploy/deploy.sh --install-helper   one-time server setup (asks for your sudo password)
#
# The server side is deploy/diana-release.sh, installed as
# /usr/local/sbin/diana-release with a sudoers rule that lets your user run
# only that command without a password. That is what lets GitHub Actions
# deploy (.github/workflows/ci.yml). --install-helper installs or updates both;
# run it again whenever deploy/diana-release.sh changes.
#
# Settings (environment variables):
#   HOST=vultr          ssh host (an ~/.ssh/config alias)
#   KEEP=5              releases to keep on the server
#   ALLOW_DIRTY=1       deploy with uncommitted changes
set -euo pipefail

HOST=${HOST:-vultr}
KEEP=${KEEP:-5}
HELPER=/usr/local/sbin/diana-release

cd "$(dirname "$0")/.."

usage() { awk 'NR > 1 && /^#/ { sub(/^# ?/, ""); print; next } NR > 1 { exit }' "$0"; }
step() { printf '\n\033[1m==> %s\033[0m\n' "$*"; }

# sudo -n when there is no terminal (CI), so a missing sudoers rule fails
# instead of hanging on a password prompt.
if [ -t 0 ]; then SSH_TTY_FLAG=-t SUDO=sudo; else SSH_TTY_FLAG=-T SUDO="sudo -n"; fi

helper() {
	if ! ssh "$HOST" test -x $HELPER; then
		echo "$HELPER is not installed on $HOST. Run: deploy/deploy.sh --install-helper" >&2
		exit 1
	fi
	ssh $SSH_TTY_FLAG "$HOST" "$SUDO $HELPER $(printf '%q ' "$@")"
}

install_helper() {
	step "Installing $HELPER and its sudoers rule on $HOST"
	local tmp user
	tmp=$(ssh "$HOST" 'mktemp /tmp/diana-release.sh.XXXXXX')
	scp -q deploy/diana-release.sh "$HOST:$tmp"
	user=$(ssh "$HOST" id -un)
	ssh -t "$HOST" "sudo bash -c $(printf %q "
		set -e
		install -o root -g root -m 755 $tmp $HELPER
		rm -f $tmp
		printf '%s\n' '$user ALL=(root) NOPASSWD: $HELPER' > /etc/sudoers.d/diana-release.new
		chmod 440 /etc/sudoers.d/diana-release.new
		visudo -cqf /etc/sudoers.d/diana-release.new
		mv /etc/sudoers.d/diana-release.new /etc/sudoers.d/diana-release
		echo 'installed $HELPER; $user may run it without a password'
	")"
}

deploy() {
	if [ -z "${ALLOW_DIRTY:-}" ] && [ -n "$(git status --porcelain)" ]; then
		echo "working tree has uncommitted changes (ALLOW_DIRTY=1 to deploy anyway)" >&2
		exit 1
	fi
	local rel remote_tar
	rel=$(date -u +%Y%m%d-%H%M%S)-$(git rev-parse --short HEAD)

	step "Building $rel"
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 make build >/dev/null
	tarball=$(mktemp)
	trap 'rm -f "$tarball"' EXIT
	tar czf "$tarball" bin/diana bin/diana-db bin/diana-read data deploy

	step "Uploading to $HOST"
	remote_tar=$(ssh "$HOST" 'mktemp /tmp/diana-release.XXXXXX')
	scp -q "$tarball" "$HOST:$remote_tar"

	step "Installing on $HOST"
	helper install "$remote_tar" "$rel" "$KEEP"
}

case "${1:-}" in
"") deploy ;;
--rollback) helper rollback ;;
--status) helper status ;;
--install-helper) install_helper ;;
-h | --help) usage; exit 0 ;;
*) usage >&2; exit 2 ;;
esac
