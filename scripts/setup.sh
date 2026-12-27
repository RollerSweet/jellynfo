#!/bin/sh
# Makes .env with random secrets. An existing .env is never changed.
set -eu
cd "$(dirname "$0")/.."

if [ -e .env ]; then
	echo ".env is already there, nothing was changed."
	exit 0
fi

random() {
	od -An -v -tx1 -N"$1" /dev/urandom | tr -d ' \n'
}

umask 077
new=.env.new.$$
trap 'rm -f "$new"' EXIT
while IFS= read -r line; do
	case $line in
	SECRET_KEY=) echo "SECRET_KEY=$(random 48)" ;;
	POSTGRES_PASSWORD=) echo "POSTGRES_PASSWORD=$(random 32)" ;;
	*) printf '%s\n' "$line" ;;
	esac
done <.env.example >"$new"
mv "$new" .env

echo "Made .env with random secrets. Only you can read it. Next:

  docker compose up -d
  docker compose logs app"
