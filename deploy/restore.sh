#!/bin/bash
# Isolated recovery guest only. Never replace an existing database or settings tree.
set -euo pipefail
umask 077
(( EUID != 0 )) || { echo 'Use an isolated, unprivileged recovery account.' >&2; exit 2; }
export PATH="/usr/lib/postgresql/17/bin:$PATH"
unset PGSERVICE PGHOSTADDR PGOPTIONS
[[ $# == 5 && $1 == /* && $2 =~ ^rehearsal_[a-z0-9_]{1,48}$ && $3 == /* && $4 == /* && $5 == /* ]] ||
  { echo 'Usage: restore.sh /socket rehearsal_name /new-settings /identity /bundle' >&2; exit 2; }
[[ -S $1/.s.PGSQL.5432 && -s $4 && -s $5/database.age && -s $5/settings.age ]]
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
age -d -i "$4" -o "$work/database" "$5/database.age"
age -d -i "$4" -o "$work/settings" "$5/settings.age"
mkdir -m 700 -- "$3"
tar -xf "$work/settings" -C "$3" --no-same-owner --no-same-permissions
[[ -f $3/core.json ]]
createdb -w -h "$1" -p 5432 -T template0 "$2"
pg_restore -w -h "$1" -p 5432 --single-transaction --exit-on-error -d "$2" "$work/database"
psql -Xw -h "$1" -p 5432 -d "$2" -v ON_ERROR_STOP=1 -c 'SELECT revision FROM tianshi.config WHERE singleton'
