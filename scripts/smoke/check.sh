#!/usr/bin/env bash
#
# Uses each part of a running project through its pages and API. smoke.sh runs
# this in the project's folder:
#
#   check.sh http://localhost:18080

set -euo pipefail

url=$1
jar=$(mktemp -d)
trap 'rm -rf "$jar"' EXIT

fail() {
	echo "check failed: $1" >&2
	exit 1
}

# Asks for a path and prints the answer. It fails unless the status is the first
# argument. The rest goes to curl.
ask() {
	local want=$1 path=$2 status
	shift 2
	status=$(curl --silent --output "$jar/body" --write-out '%{http_code}' "$@" "$url$path")
	if [ "$status" != "$want" ]; then
		cat "$jar/body" >&2
		fail "$path gave status $status, not $want"
	fi
	cat "$jar/body"
}

# Fails unless the input has the text. It reads all of the input, so that the
# command before it can finish.
has() {
	grep --fixed-strings -- "$1" >/dev/null || fail "expected \"$1\" $2"
}

has_not() {
	if grep --fixed-strings -- "$1" >/dev/null; then
		fail "expected no \"$1\" $2"
	fi
}

part() {
	echo "==> check $1"
}

if [ -d internal/html ]; then
	part "the first page"
	ask 200 / | has '<html' "in the first page"
	ask 200 /static/reset.css >/dev/null
	ask 404 /static/missing.css >/dev/null
fi

if [ -f cmd/app/handlers/post_handler.go ]; then
	part "posts"
	ask 400 /api/posts --json '{"body": "no title"}' >/dev/null
	ask 400 /api/posts --json "{\"title\": \"$(printf '%0201d' 0)\"}" >/dev/null
	ask 201 /api/posts --json '{"title": "first"}' | has '"body":null' "in a post with no body"
	ask 201 /api/posts --json '{"title": "Zoë’s 🎉", "body": "second"}' >"$jar/post"
	has '"title":"Zoë’s 🎉"' "in the new post" <"$jar/post"
	has '"body":"second"' "in the new post" <"$jar/post"
	has '"created_at":"20' "in the new post" <"$jar/post"
	ask 200 /api/posts | tr -d '\n' | grep 'second.*first' >/dev/null || fail "expected the newest post first"
fi

if [ -f cmd/app/handlers/send_handler.go ]; then
	part "email"
	ask 400 /api/send -d to=ana@example.com >/dev/null
	ask 303 /api/send -d to=ana@example.com -d subject=Welcome -d body=Hello >/dev/null
	has Welcome "in the mailbox's file" <tmp/snowflake_dev_mailbox.json
fi
if [ -f internal/smtp/handler.go ]; then
	ask 200 /dev/mailbox >"$jar/mailbox"
	has Welcome "in the mailbox" <"$jar/mailbox"
	email=$(grep --only-matching '/dev/mailbox/[0-9]\+' "$jar/mailbox" | head -n 1) || fail "the mailbox has no link to the email"
	ask 200 "$email" | has Hello "in the email"
	ask 404 /dev/mailbox/999999 >/dev/null
	ask 303 /dev/mailbox/clear -X POST >/dev/null
	ask 200 /dev/mailbox | has_not Welcome "after the mailbox was cleared"
fi

if [ -d internal/storage ]; then
	part "storage"
	echo "some notes" >"$jar/notes.txt"
	ask 400 /api/storage/upload -F other=1 >/dev/null
	ask 201 /api/storage/upload -F "file=@$jar/notes.txt" | has notes.txt "in the answer to the upload"
	ask 200 /api/storage | has notes.txt "in the list of files"
	ask 200 '/api/storage?prefix=other' | has_not notes.txt "in the list of other files"
fi
if [ -f internal/storage/handler.go ]; then
	ask 200 /dev/storage | has notes.txt "on the storage page"
	ask 200 '/dev/storage/object?key=notes.txt' | has "some notes" "in the preview"
	ask 303 /dev/storage/delete -d key=notes.txt >/dev/null
	ask 404 '/dev/storage/object?key=notes.txt' >/dev/null
fi

if [ -d internal/jobs ]; then
	part "jobs"
	ask 400 /api/jobs/example -d 'not json' >/dev/null
	job=$(ask 202 /api/jobs/example --json '{"message": "hello from the smoke test"}' |
		sed -n 's/.*"task_id":"\([^"]*\)".*/\1/p')
	[ -n "$job" ] || fail "the new job has no ID"
fi
if [ -f internal/jobs/dev_jobs.go ]; then
	for _ in $(seq 30); do
		if ask 200 "/dev/jobs/$job" | grep completed >/dev/null; then
			break
		fi
		sleep 1
	done
	ask 200 "/dev/jobs/$job" >"$jar/job"
	has completed "on the job's page after 30 seconds" <"$jar/job"
	has "hello from the smoke test" "in the job's parameters" <"$jar/job"
	has process "among the job's steps" <"$jar/job"
	ask 200 /dev/jobs | has "$job" "in the list of jobs"
	ask 200 '/dev/jobs?state=completed' | has "$job" "among the completed jobs"
	ask 200 '/dev/jobs?state=failed' | has_not "$job" "among the failed jobs"
	ask 400 '/dev/jobs?state=lost' >/dev/null
	ask 404 /dev/jobs/00000000-0000-0000-0000-000000000000 >/dev/null
fi

if [ -f internal/db/dev_db.go ]; then
	part "the database page"
	sql() {
		ask 200 /dev/db/query --data-urlencode "query=$1"
	}
	sql "DROP TABLE IF EXISTS smoke_notes" >/dev/null
	sql "DROP TABLE IF EXISTS smoke_numbers" >/dev/null
	sql "CREATE TABLE smoke_notes (code VARCHAR(20) PRIMARY KEY, body VARCHAR(100), place INTEGER)" >/dev/null
	ask 200 /dev/db | has smoke_notes "in the list of tables"
	ask 200 /dev/db/tables/smoke_notes/new | has place "in the form for a new row"
	for code in 1 2 3; do
		ask 303 /dev/db/tables/smoke_notes/create -d "code=$code" -d "body=note $code" -d "place=$code" >/dev/null
	done
	ask 200 '/dev/db/tables/smoke_notes?limit=2' >"$jar/rows"
	has "note 2" "on the first page of rows" <"$jar/rows"
	has_not "note 3" "on the first page of rows" <"$jar/rows"
	ask 200 '/dev/db/tables/smoke_notes?limit=2&cursor=2' | has "note 3" "on the second page of rows"
	ask 200 '/dev/db/tables/smoke_notes?limit=2&cursor=3&dir=prev' | has "note 1" "on the page before"
	# Compared as text, 10 would come before 9.
	sql "CREATE TABLE smoke_numbers (id INTEGER PRIMARY KEY, body VARCHAR(100))" >/dev/null
	sql "INSERT INTO smoke_numbers VALUES (9, 'nine'), (10, 'ten')" >/dev/null
	ask 200 '/dev/db/tables/smoke_numbers?cursor=9' | has ten "after row 9"
	ask 200 '/dev/db/tables/smoke_numbers?cursor=10' | has_not nine "after row 10"
	sql "DROP TABLE smoke_numbers" >/dev/null

	ask 303 /dev/db/tables/smoke_notes/update -d _pk_code=1 -d body=changed -d place=1 >/dev/null
	ask 200 '/dev/db/tables/smoke_notes/rows?code=1' | has changed "in the row"
	ask 303 /dev/db/tables/smoke_notes/update -d _pk_code=1 -d body= -d _null_body=on -d place=1 >/dev/null
	sql "SELECT COUNT(*) + 40 FROM smoke_notes WHERE body IS NULL AND place = 1" | has 41 "for the one row with no body"
	ask 303 /dev/db/tables/smoke_notes/delete -d _pk_code=1 >/dev/null
	ask 404 '/dev/db/tables/smoke_notes/rows?code=1' >/dev/null
	ask 404 /dev/db/tables/missing >/dev/null
	sql "SELECT * FROM missing" | has missing "in the error"
	sql "DROP TABLE smoke_notes" >/dev/null
	ask 200 /dev/db | has_not smoke_notes "after the table was dropped"
fi

if [ -f cmd/app/local.go ]; then
	part "that other sites cannot use the dev pages"
	pages=()
	if [ -d internal/storage ]; then pages+=(/dev/storage/file); fi
	if [ -f internal/db/dev_db.go ]; then pages+=(/dev/db); fi
	if [ -f internal/jobs/dev_jobs.go ]; then pages+=(/dev/jobs); fi
	if [ -f internal/smtp/handler.go ]; then pages+=(/dev/mailbox); fi
	for page in "${pages[@]}"; do
		ask 403 "$page" -H 'Host: evil.example' >/dev/null
	done
	if [ -f internal/db/dev_db.go ]; then
		ask 403 /dev/db/query -H 'Origin: https://evil.example' -d 'query=SELECT 1' >/dev/null
	fi
fi
