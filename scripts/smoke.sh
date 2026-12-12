#!/usr/bin/env bash
#
# Generates a project, runs its own checks, then starts it, uses each of its
# parts and stops it.
#
# The tests only render the templates. This finds what they cannot: code that
# does not compile, pages that do not work with a real database, and new releases
# of packages that break new projects.
#
#   scripts/smoke.sh -d postgres --jobs absurd --dev-jobs-dashboard
#
# Takes the flags of `snowflake run`. Uses its own ports, so it can run beside
# your other projects. Set KEEP=1 to keep the project, and IMAGE=1 to build and
# start its container image too.

set -euo pipefail

repo=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
project="$work/smoke"
log="$work/app.log"
port=18080
app=
container=

cleanup() {
	status=$?
	if [ -n "$container" ]; then
		if [ "$status" -ne 0 ]; then
			echo "--- container log"
			"$runtime" logs "$container" || true
		fi
		"$runtime" rm -f "$container" >/dev/null || true
	fi
	if [ -n "$app" ]; then
		kill "$app" 2>/dev/null || true
	fi
	if [ "$status" -ne 0 ] && [ -f "$log" ]; then
		echo "--- app log"
		cat "$log"
	fi
	if [ -f "$project/devenv.yaml" ]; then
		make -C "$project" devenv.reset || true
	fi
	if [ -n "${KEEP:-}" ]; then
		echo "kept $project"
	else
		rm -rf "$work"
	fi
}
trap cleanup EXIT

# Waits until the app answers on its port.
wait_healthy() {
	curl --fail --silent --retry 30 --retry-delay 1 --retry-connrefused "http://localhost:$port/health" ||
		{ echo "the app did not become healthy"; exit 1; }
	echo
}

# Another server on this port would answer in the app's place.
if curl --silent --output /dev/null "http://localhost:$port"; then
	echo "something already listens on port $port; is another smoke test running?"
	exit 1
fi

(cd "$repo" && go build -o "$work/snowflake" .)
"$work/snowflake" run smoke --output "$work" --git=false "$@"
cd "$project"

sed -i.bak \
	-e "s/^PORT=.*/PORT=$port/" \
	-e 's/^DB_PORT=.*/DB_PORT=15432/' \
	.env
rm .env.bak

# Add a table with every type of column, and a query that reads it.
if [ -f sqlc.yaml ]; then
	engine=$(sed -n 's/^- engine: "\(.*\)"/\1/p' sqlc.yaml)
	cp "$repo/scripts/smoke/$engine.sql" cmd/app/sql/migrations/00002_samples.sql
	printf -- '-- name: ListSamples :many\nSELECT * FROM samples ORDER BY id;\n' >cmd/app/sql/queries/samples.sql
	make sqlc
	module=$(go list -m)
	sed "s#\"smoke/#\"$module/#" "$repo/scripts/smoke/samples_test.go.txt" >cmd/app/repo/samples_test.go
	make tidy
fi

make setup
make ci
if [ -d infra ]; then
	make infra.check
fi

./bin/app >"$log" 2>&1 &
app=$!

wait_healthy
"$repo/scripts/smoke/check.sh" "http://localhost:$port"

kill -TERM "$app"
wait "$app" || { echo "the app did not stop cleanly"; exit 1; }
app=

if [ -d cmd/migrator ]; then
	make db.down db.reset db
fi

if [ -n "${IMAGE:-}" ] && [ -f Dockerfile ]; then
	make docker.build
	runtime=$(sed -n 's/^CONTAINER_RUNTIME := //p' Makefile)
	# The container shares this machine's network, to reach the databases. In
	# production it would ask for settings that only a cloud has.
	container=$("$runtime" run --detach --network host --add-host localhost:127.0.0.1 -v "$PWD/.env:/app/.env:ro" \
		-e ENVIRONMENT=development -e "PORT=$port" smoke-app:latest \
		sh -c 'if [ -f migrator ]; then ./migrator up; fi && exec ./main')
	wait_healthy
fi
echo "smoke test passed: ${*:-no flags}"
