---
title: Deploy
description: Build the app or its container image, pass it settings and run the migrations.
---

## Before you go live

- Set `ENVIRONMENT=production`. Without it, email and files go to local files
  and the [dashboards](dashboards.md) are open to all.
- Set `GIN_MODE=release`.
- Set your own allowed origins in `cmd/app/router.go`. `cors.Default()` lets
  any site call the API.
- Remove the example routes, or put them behind a login: `/api/send`,
  `/api/storage`, `/api/storage/upload` and `/api/jobs/example`.

## Build an image

```sh
make docker.build
make docker.run
```

`make docker.build` uses Podman or Docker, whichever you chose. The image runs
as a user without root rights and listens on port 8080. It sets `ENVIRONMENT`,
`GIN_MODE` and `PORT` for production, and these win over `.env`.

If the project uses [HTML](html.md), run `make templ` before you build from a
fresh clone. The Dockerfile does not run it.

`make docker.run` mounts your `.env`. Inside the container `localhost` is the
container, so point `DATABASE_CONN_STRING` at an address it can reach.

> [!NOTE] SQLite
> A project with SQLite and no key-value store gets no Dockerfile, so these two
> commands fail. Build the program and run it on a server with a disk.

## Build a program

```sh
make build
```

This writes `bin/app`. It holds the static files, so you can copy it alone. A
project with SQLite needs a C compiler to build, and must be built for the
system it will run on.

## Settings

Set [environment variables](env.md) however your host does it. The app reads
`.env` if it is there and goes on without it. A variable that is already set
wins over the file.

Do not put secrets in the image.

## Run the migrations

The app does not run migrations when it starts. Build the migrator and run it
before each release:

```sh
go build -o bin/migrator ./cmd/migrator
./bin/migrator up
```

The image does not hold the migrator. Run it from CI or your own machine, with
`DATABASE_CONN_STRING` set to the live database.

## Check it

Point your host's health check at `/api/health`. It answers 503 when the
database or key-value store is down.
