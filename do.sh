#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"

if [[ -f .env ]]; then
	set -a
	# shellcheck disable=SC1091
	source .env
	set +a
fi

export MIGRATE_DATABASE_URL="${MIGRATE_DATABASE_URL:-postgres://rbac:rbac@localhost:${POSTGRES_HOST_PORT:-5432}/rbac?sslmode=disable}"

usage() {
	cat <<'EOF'
Usage: ./do.sh <command>

  clean-migration   Apply the database structure
  seed-migration    Apply the database structure and demo accounts
  run-test          Run the tests (Docker must be running)
EOF
}

wait_for_postgres() {
	docker compose up -d postgres
	echo "Waiting for the database..."
	for _ in $(seq 1 30); do
		if docker compose exec -T postgres pg_isready -U rbac -d rbac >/dev/null 2>&1; then
			return 0
		fi
		sleep 1
	done
	echo "The database did not start. Is Docker running?" >&2
	exit 1
}

case "${1:-}" in
clean-migration)
	wait_for_postgres
	SKIP_SEED=1 go run ./cmd/migrate
	;;
seed-migration)
	wait_for_postgres
	go run ./cmd/migrate
	;;
run-test)
	go test ./...
	;;
*)
	usage
	exit 1
	;;
esac
