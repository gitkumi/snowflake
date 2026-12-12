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
      env/           the app's settings
      handlers/      HTTP handlers
      service/       one service per resource
      repo/          Go code that sqlc writes; do not edit it
      sql/
        migrations/  the schema
        queries/     the queries sqlc reads
    migrator/        runs the migrations
  internal/
    db/              opens the database
    env/             reads environment variables
    html/            pages, components and static files
    jobs/            background jobs
    pagination/      cursors for lists
    smtp/            email
    storage/         files
  .air.toml          reload settings
  .env               your settings; git ignores it
  .env.example       settings to copy
  devenv.yaml        the database and key-value store containers
  Dockerfile
  Makefile
  sqlc.yaml
```

You get only the folders for the parts you chose. `service/` and `repo/`
appear with your first [resource](resources.md).

## How it starts

`main.go` reads `.env`, opens each connection and passes them to `newServer`.
If a database is down, the app stops with an error.

`newServer` keeps the connections on the `server` struct and calls `newRouter`,
so every route can reach them:

```go
api.GET("/health", handlers.HandleHealth(handlers.HealthDependencies{
	DB: s.db,
}))
```

A handler is a function that takes what it needs and returns a
`gin.HandlerFunc`. There are no globals to set up in a test.

## How it stops

On <kbd>Ctrl</kbd> <kbd>C</kbd> or `SIGTERM` the server takes no new requests
and gives the open ones ten seconds to finish.

## Health

`GET /api/health` checks the database and the key-value store:

```json
{ "db": "ok", "status": "ok", "valkey": "ok" }
```

It answers 503 if one is down, so a load balancer can use it.
