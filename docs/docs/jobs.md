---
title: Jobs
description: Run work in the background with Absurd, which keeps its queue in Postgres.
---

```sh
snowflake run acme -d postgres --jobs absurd
```

[Absurd](https://github.com/earendil-works/absurd) keeps jobs in your Postgres
database, so you run no other server. Jobs work only with Postgres.

`make db.up` adds Absurd's tables and creates the queue. `JOBS_QUEUE_NAME`
names it.

The worker runs inside the app. It starts and stops with the server.

## Try the example

```sh
curl localhost:8080/api/jobs/example -d '{"message":"hi"}'
```

The app answers 202 with the job's ids, and the log shows the job run:

```text
INF processing example job task_id=01a26a0e-… message=hi
```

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
