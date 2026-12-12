---
title: Your own server
description: Build the app or its container image, pass it settings and run the migrations.
---

This page is for a project without `--cloud`, on a host you choose. To have the
servers made for you, see [Google Cloud](gcp.md). Work through
[Before you go live](go-live.md) first.

## Build an image

```sh
make docker.build
make docker.run
```

`make docker.build` uses Podman or Docker, whichever you chose. The image runs
as a user without root rights and listens on port 8080. It sets `ENVIRONMENT`,
`GIN_MODE` and `PORT` for production, and these win over `.env`.

`.dockerignore` keeps `.env`, local databases and `tmp` out of the build.

`make docker.run` mounts your `.env`. The image runs as production, so `.env`
must hold the settings that production needs. Inside the container `localhost`
is the container, so point `DATABASE_CONN_STRING` at an address it can reach.

> [!NOTE] SQLite
> A project with SQLite and no cloud gets no Dockerfile and neither of these
> commands. Build the program and run it on a server with a disk.

## Build a program

```sh
make build
```

This writes `bin/app`. It holds the static files, so you can copy it alone. A
project with SQLite needs a C compiler to build, and must be built for the
system it will run on.

## Pass the settings

Set [environment variables](env.md) however your host does it. The app reads
`.env` if it is there and goes on without it. If a setting it needs is missing,
it does not start and says which.

## Run the migrations

Run them before each release. The image holds the migrator, which needs only
`DATABASE_CONN_STRING`:

```sh
podman run --rm -e DATABASE_CONN_STRING="..." acme-app ./migrator up
```

Without the image, build it yourself. It holds the migrations, so you can copy it
alone:

```sh
go build -o bin/migrator ./cmd/migrator
./bin/migrator up
```

## Run the worker

If you chose jobs, the worker runs inside the app. If your host gives an app no
processor time between requests, [run it apart](jobs.md#run-the-worker-apart).

## Check it

Point your host's health check at [`/health`](layout.md#health).
