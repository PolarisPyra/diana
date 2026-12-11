#!/bin/sh
# Dump the Diana database to a timestamped pg_dump archive, check that the
# archive reads back, and delete archives older than KEEP_DAYS. Run nightly by
# diana-backup.timer; settings come from /etc/diana/backup.env.
#
#   BACKUP_DIR     where archives go           (default /var/backups/diana)
#   KEEP_DAYS      days of archives to keep    (default 14)
#   BACKUP_REMOTE  optional rsync destination for an off-box copy,
#                  e.g. backup@host:/srv/diana (uses the running user's ssh key)
#   PGDATABASE, PGHOST, PGPORT, PGUSER, PGPASSWORD
#                  standard libpq settings     (default database: aime,
#                  connecting over the local socket)
#
# Restore with:  createdb -O aime aime && pg_restore -d aime --no-owner <file>
set -eu

BACKUP_DIR=${BACKUP_DIR:-/var/backups/diana}
KEEP_DAYS=${KEEP_DAYS:-14}
PGDATABASE=${PGDATABASE:-aime}
export PGDATABASE

umask 077
mkdir -p "$BACKUP_DIR"

stamp=$(date +%Y%m%d-%H%M%S)
out="$BACKUP_DIR/$PGDATABASE-$stamp.dump"
tmp="$out.partial"
trap 'rm -f "$tmp"' EXIT

pg_dump --format=custom --compress=6 --file="$tmp"
# A dump that pg_restore cannot list is useless; fail rather than keep it.
pg_restore --list "$tmp" >/dev/null
mv "$tmp" "$out"
echo "wrote $out ($(wc -c <"$out") bytes)"

find "$BACKUP_DIR" -maxdepth 1 -name "$PGDATABASE-*.dump" -mtime +"$KEEP_DAYS" -print -delete

if [ -n "${BACKUP_REMOTE:-}" ]; then
	rsync -a "$out" "$BACKUP_REMOTE/"
	echo "copied to $BACKUP_REMOTE"
fi
