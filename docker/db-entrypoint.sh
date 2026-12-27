#!/bin/sh
# Starts PostgreSQL for Jellynfo.
#
# The name and password come from the same .env secret the app reads. Without a
# password in .env, one is made here on the first start and shared with the app
# through a small volume that only these two containers have.
set -eu

file=${JELLYNFO_ENV_FILE:-/run/secrets/jellynfo.env}
shared=/run/jellynfo-db/password

fail() {
	echo "Jellynfo database: $*" >&2
	exit 1
}

# The rules of .env, as the app applies them: KEY=VALUE, quotes are optional,
# " #" starts a comment and the last line for a key wins. Nothing is executed.
rules='
function trim(s) { gsub(/^[ \t\r]+|[ \t\r]+$/, "", s); return s }
{
	line = $0
	sub(/^\357\273\277/, "", line)
	line = trim(line)
	at = index(line, "=")
	if (line == "" || substr(line, 1, 1) == "#" || !at) next
	name = substr(line, 1, at - 1)
	sub(/^export /, "", name)
	if (trim(name) != key) next
	v = trim(substr(line, at + 1))
	q = substr(v, 1, 1)
	if (q == "\"" || q == "\047") {
		v = substr(v, 2)
		v = substr(v, 1, index(v, q) - 1)
	} else if (q == "#") {
		v = ""
	} else {
		end = index(v, " #")
		if (!end) end = index(v, "\t#")
		if (end) v = trim(substr(v, 1, end - 1))
	}
	found = v
}
END { printf "%s", found }'

# value KEY DEFAULT
value() {
	eval "v=\${$1:-}"
	if [ -z "$v" ] && [ -e "$file" ]; then
		v=$(awk -v key="$1" "$rules" "$file") || fail "can't read $file"
	fi
	printf '%s' "${v:-$2}"
}

random() {
	od -An -v -tx1 -N32 /dev/urandom | tr -d ' \n'
}

user=$(value POSTGRES_USER jellynfo)
name=$(value POSTGRES_DB jellynfo)
password=$(value POSTGRES_PASSWORD '')
unset POSTGRES_USER POSTGRES_DB POSTGRES_PASSWORD

# Both end up inside SQL, so only plain names are accepted.
for n in "$user" "$name"; do
	case $n in
	'' | [!a-z_]* | *[!a-z0-9_]*) fail "POSTGRES_USER and POSTGRES_DB may only have small letters, digits and _" ;;
	postgres | template0 | template1 | pg_*) fail "\"$n\" belongs to PostgreSQL itself. Choose another name in .env" ;;
	esac
done

if [ -z "$password" ]; then
	if [ ! -s "$shared" ]; then
		random >"$shared.new"
		chmod 444 "$shared.new"
		mv "$shared.new" "$shared"
		echo "Jellynfo database: POSTGRES_PASSWORD is not set in .env, so a random one was made"
	fi
	password=$(cat "$shared")
fi

# The first start. The administrator of PostgreSQL gets a password nobody
# knows; the app never uses that account.
if [ ! -s "$PGDATA/PG_VERSION" ]; then
	POSTGRES_PASSWORD=$(random) docker-ensure-initdb.sh postgres
fi

# Give the app its account and its database, and the password that is in .env
# now. This happens before anyone can connect, without a network.
as=
if [ "$(id -u)" = 0 ]; then
	as='gosu postgres'
fi
sql() {
	$as postgres --single -c log_min_error_statement=panic -D "$PGDATA" postgres 2>&1 ||
		true
}
known=$(echo "SELECT 'db-exists' FROM pg_database WHERE datname = '$name'" | sql)
quoted=$(printf '%s' "$password" | sed "s/'/''/g")
answer=$(
	{
		echo "DO \$\$ BEGIN IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = '$user') THEN CREATE ROLE \"$user\"; END IF; END \$\$"
		printf '%s\n' "ALTER ROLE \"$user\" LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD '$quoted'"
		case $known in
		*'"db-exists"'*) ;;
		*) echo "CREATE DATABASE \"$name\" OWNER \"$user\"" ;;
		esac
		echo "SELECT 'all-set' FROM pg_database d JOIN pg_roles r ON r.rolname = '$user' WHERE d.datname = '$name'"
	} | sql
)
case $answer in
*ERROR:* | *FATAL:* | *PANIC:*) ready=no ;;
*'"all-set"'*) ready=yes ;;
*) ready=no ;;
esac
if [ $ready = no ]; then
	printf '%s\n' "$known" "$answer" | grep -E 'ERROR|FATAL|PANIC|HINT|DETAIL' >&2 || true
	fail "could not prepare the account and the database"
fi
unset password quoted answer known

exec docker-entrypoint.sh postgres "$@"
