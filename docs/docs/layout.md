---
title: Project layout
description: Where things live in a Snowflake project and how the app starts.
---

```text
acme/
  cmd/
    app/
      main.go        reads the settings, opens connections, starts the server
      server.go      the server and how it stops
      router.go      every route
      local.go       keeps others out of the /dev pages
      env/           the app's settings
      handlers/      HTTP handlers
      repo/          Go code that sqlc writes; do not edit it
      sql/
        migrations/  the schema
        queries/     the queries sqlc reads
    migrator/        runs the migrations
    start/           fetches the SQLite database and starts the app in a cloud
  internal/
    db/              opens the database
    env/             reads environment variables
    html/            pages, components and static files
    jobs/            background jobs
    lock/            lets one copy of the app have the SQLite database
    pagination/      cursors for lists
    secrets/         reads secrets
    smtp/            email
    storage/         files
  infra/             OpenTofu files
  scripts/deploy.sh  what make deploy runs
  .github/workflows/ runs make ci on GitHub
  .air.toml          reload settings
  .dockerignore      files to keep out of the image
  .env               your settings; git ignores it
  .env.example       settings to copy
  devenv.yaml        the database container
  Dockerfile
  go.tool.mod        the versions of the tools
  litestream.yml     how Litestream copies the SQLite database to a bucket
  Makefile
  sqlc.yaml
```

You get only the folders for the parts you chose.
[`--cloud gcp`](gcp.md#what-it-changes) brings `infra/`, `internal/secrets` and
`scripts/deploy.sh`. With SQLite as well, it brings `cmd/start`, `internal/lock`
and `litestream.yml`.

`make sqlc` writes `repo/` from your [queries](database.md#queries). Keep it in
git.

## The example

Every project with a database has a small API for posts. A request to `/api/posts`
goes through these files in `cmd/app`:

| File                             | Holds                              |
| -------------------------------- | ---------------------------------- |
| `router.go`                      | the path of each handler           |
| `handlers/post_handler.go`       | the code that answers each request |
| `repo/posts.sql.go`              | the Go code that sqlc writes       |
| `sql/queries/posts.sql`          | the SQL that reads and writes      |
| `sql/migrations/00001_posts.sql` | the table                          |

[Add a feature](add-feature.md) builds on it. When you no longer need it,
[remove it](go-live.md#remove-the-posts).

## How it starts

`main.go` reads `.env`, opens each connection and passes them to `newServer` in
a `deps` struct. If a database is down, the app stops with an error.

The `server` struct embeds `deps`, so every route in `newRouter` can reach them:

```go
router.GET("/health", handlers.HandleHealth(handlers.HealthDependencies{
	DB: s.db,
}))
```

To add a connection, give `deps` a field and set it in `main.go`.

A handler is a function that takes what it needs and returns a
`gin.HandlerFunc`. There are no globals to set up in a test.

## How it stops

On <kbd>Ctrl</kbd> <kbd>C</kbd> or `SIGTERM` the server takes no new requests
and gives the open ones, and running [jobs](jobs.md), eight seconds to finish.
Press <kbd>Ctrl</kbd> <kbd>C</kbd> again to stop at once.

## Health

`GET /health` checks the database:

```json
{ "db": "ok", "status": "ok" }
```

It answers 503 if the database is down, so a load balancer can use it.
