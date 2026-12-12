---
title: Jobs
description: Run work in the background with Absurd, which keeps its queue in Postgres.
---

```sh
snowflake run acme -d postgres --jobs absurd
```

[Absurd](https://github.com/earendil-works/absurd) keeps jobs in your Postgres
database, so you run no other server. Jobs work only with Postgres.

The other choice is `none`, the default. The project then has no worker, no queue
and no `internal/jobs`.

`make db.up` adds Absurd's tables and creates the queue. `JOBS_QUEUE_NAME`
names it.

The worker runs inside the app. It starts and stops with the server. When the
app stops, running jobs get eight seconds to finish; Absurd runs the rest again
later.

Add `--dev-jobs-dashboard` to see the jobs at [`/dev/jobs`](dashboards.md).

## Try the example

```sh
curl localhost:8080/api/jobs/example -d '{"message":"hi"}'
```

The app answers 202 with the job's ids, and the log shows the job run:

```text
INF processing example job task_id=01a26a0e-… message=hi
```

Anyone who can reach this route can start jobs. Remove it or put it behind a login
[before you go live](go-live.md).

## Write a job

Add a file to `internal/jobs`:

```go
package jobs

import (
	"context"
	"log/slog"

	"github.com/earendil-works/absurd/sdks/go/absurd"
)

type WelcomeParams struct {
	Email string `json:"email"`
}

type WelcomeResult struct {
	Sent bool `json:"sent"`
}

var Welcome = absurd.Task(
	"welcome",
	func(ctx context.Context, params WelcomeParams) (WelcomeResult, error) {
		return absurd.Step(ctx, "send", func(ctx context.Context) (WelcomeResult, error) {
			slog.Info("welcome", "email", params.Email)
			return WelcomeResult{Sent: true}, nil
		})
	},
)
```

Register it in `internal/jobs/tasks.go`:

```go
func Register(client *absurd.Client) {
	client.MustRegister(ExampleJob)
	client.MustRegister(Welcome)
}
```

Start it from a handler that has the client, which the server holds as
`s.jobs`:

```go
spawned, err := jobs.Welcome.Spawn(ctx, client, jobs.WelcomeParams{
	Email: "ada@example.com",
})
```

## Steps

Absurd saves the result of each step. If the app dies halfway through a job,
the job goes on from the last step it finished. Put each thing you do not want
done twice, such as a charge or an email, in its own step.

A step that dies before it is saved runs again, so it should be safe to repeat.

## Run the worker apart

Some hosts give an app no processor time between requests, and then jobs stall.
There, run the app twice, once as `web` and once as `worker`. With
[`--cloud gcp`](gcp.md), this is done for you. `APP_ROLE` says what each one runs:

| `APP_ROLE` | Runs                       |
| ---------- | -------------------------- |
| `all`      | both; this is the default  |
| `web`      | the server                 |
| `worker`   | the worker, with no server |

## Update Absurd

The Go package and the schema in `internal/jobs/schema` must come from the same
release. Snowflake pins both. To move to a newer one, such as from 0.5.1 to
0.6.0:

1. From [the release](https://github.com/earendil-works/absurd/releases), save
   `absurd.sql` over `internal/jobs/schema/absurd.sql`, and put
   `0.5.1-0.6.0.sql` in `internal/jobs/schema/upgrades`.
2. Set `schemaVersion` in `internal/jobs/jobs.go` to `0.6.0`.
3. Run `go get github.com/earendil-works/absurd/sdks/go/absurd@v0.6.0`.
4. Run `make db.up`.

New databases get `absurd.sql`. Older ones get each upgrade they lack, so keep
the old upgrade files. If one is missing, `make db.up` stops and names it.
