#!/bin/bash
# Run as the local PostgreSQL peer with read access to a private settings snapshot.
set -euo pipefail
umask 077
export PATH="/usr/lib/postgresql/17/bin:$PATH"
unset PGSERVICE PGHOSTADDR PGOPTIONS
[[ $# == 5 && $1 == /* && $2 =~ ^[a-z][a-z0-9_]*$ && $3 == /* && $4 == /* && $5 == /* ]] ||
  { echo 'Usage: backup.sh /socket database /settings /recipient /backup-directory' >&2; exit 2; }
[[ -S $1/.s.PGSQL.5432 && -f $3/core.json && -s $4 && -d $5 ]]
work=$(mktemp -d "$5/.pending.XXXXXXXX")
trap 'rm -rf -- "$work"' EXIT
peer=()
if (( EUID == 0 )); then peer=(runuser -u tianshi-migrate --); fi
"${peer[@]}" pg_dump -w -h "$1" -p 5432 -Fc -d "$2" | age -R "$4" > "$work/database.age"
tar -C "$3" -cf - . | age -R "$4" > "$work/settings.age"
dest="$5/tianshi-$(date -u +%Y%m%dT%H%M%SZ)-${work##*.}"
mv -T -- "$work" "$dest"
trap - EXIT
printf '%s\n' "$dest"
