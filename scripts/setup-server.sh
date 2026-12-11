#!/usr/bin/env bash
# Installs (or updates) the release helpers on the server. Run it on your PC;
# it asks for your sudo password on the server once.
#
#   scripts/setup-server.sh     (or: make setup-server)
#
# The CI deploy jobs only ever run two commands as root on the server:
#   /usr/local/sbin/diana-release     (backend/deploy/diana-release.sh)
#   /usr/local/sbin/cozynet-release   (frontend/deploy/cozynet-release.sh)
# This copies both there and adds one sudoers rule that lets your user run
# exactly those two without a password. CI checks that the installed copies
# match the repo and refuses to deploy if they don't, so run this again
# whenever either helper changes.
set -euo pipefail

HOST=${HOST:-vultr}
[ -t 0 ] && [ -t 1 ] || { echo "Run this from a terminal: it asks for passwords." >&2; exit 1; }
cd "$(dirname "$0")/.."

helpers=(backend/deploy/diana-release.sh frontend/deploy/cozynet-release.sh)
user=$(ssh "$HOST" id -un)
tmp=$(ssh "$HOST" 'mktemp -d /tmp/release-helpers.XXXXXX')
scp -q "${helpers[@]}" "$HOST:$tmp/"

echo "Installing the release helpers on $HOST (sudo asks for your password)"
ssh -t "$HOST" "sudo bash -c $(printf %q "
	set -e
	install -o root -g root -m 755 $tmp/diana-release.sh /usr/local/sbin/diana-release
	install -o root -g root -m 755 $tmp/cozynet-release.sh /usr/local/sbin/cozynet-release
	rm -rf $tmp
	printf '%s\n' '$user ALL=(root) NOPASSWD: /usr/local/sbin/diana-release, /usr/local/sbin/cozynet-release' > /etc/sudoers.d/release-helpers.new
	chmod 440 /etc/sudoers.d/release-helpers.new
	visudo -cqf /etc/sudoers.d/release-helpers.new
	mv /etc/sudoers.d/release-helpers.new /etc/sudoers.d/release-helpers
	rm -f /etc/sudoers.d/diana-release
")"

echo "Checking"
for h in "${helpers[@]}"; do
	name=$(basename "$h" .sh)
	want=$(sha256sum "$h" | cut -d' ' -f1)
	have=$(ssh "$HOST" "sha256sum /usr/local/sbin/$name" | cut -d' ' -f1)
	[ "$want" = "$have" ] || { echo "$name on $HOST doesn't match $h" >&2; exit 1; }
	ssh "$HOST" "sudo -n /usr/local/sbin/$name status" | sed "s/^/  $name: /"
done
echo "Done. $user can run both helpers without a password."
