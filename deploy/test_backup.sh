#!/bin/bash
set -euo pipefail
(( EUID != 0 ))
export PATH="${PGBIN:-/usr/lib/postgresql/17/bin}:$PATH"
unset PGSERVICE PGHOSTADDR PGOPTIONS PGUSER
dir=$(mktemp -d)
export PGHOST="$dir" PGPORT=5432 PGDATABASE=postgres
trap 'pg_ctl -D "$dir/db" -m fast -w stop && rm -rf -- "$dir"' EXIT
initdb -D "$dir/db" --auth-local=peer --auth-host=reject --no-locale -E UTF8 >/dev/null
pg_ctl -D "$dir/db" -l "$dir/log" -o "-c listen_addresses= -k $dir" -w start
mkdir "$dir/settings" "$dir/out"
echo '{"Synthetic":true}' > "$dir/settings/core.json"
age-keygen -o "$dir/key"
age-keygen -y "$dir/key" > "$dir/recipient"
psql -X -v ON_ERROR_STOP=1 <<'SQL'
CREATE ROLE reader;
CREATE SCHEMA tianshi;
CREATE TABLE tianshi.config(revision integer, singleton boolean);
INSERT INTO tianshi.config VALUES (42,true);
GRANT USAGE ON SCHEMA tianshi TO reader;
GRANT SELECT ON tianshi.config TO reader;
SQL
bundle=$(bash deploy/backup.sh "$dir" postgres "$dir/settings" "$dir/recipient" "$dir/out")
restore() { bash deploy/restore.sh "$dir" rehearsal_test "$dir/$1" "$dir/key" "$bundle"; }
restore recovered
cmp "$dir/settings/core.json" "$dir/recovered/core.json"
[[ $(psql -XAt -d rehearsal_test -c "SELECT revision FROM tianshi.config WHERE has_table_privilege('reader','tianshi.config','SELECT') AND NOT has_table_privilege('reader','tianshi.config','UPDATE')") == 42 ]]
if restore duplicate; then exit 1; fi
truncate -s 64 "$bundle/database.age"
if restore corrupt; then exit 1; fi
[[ ! -e $dir/corrupt ]]
echo 'Encrypted recovery passed'
