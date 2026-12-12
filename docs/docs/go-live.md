---
title: Before you go live
description: What to change in every project before strangers can reach it, and how to choose where it runs.
---

A new project is set up for your own machine. Work through this page before
strangers can reach the app, wherever it runs.

## Close the example routes

Some parts come with a route that shows how they work. None of them asks for a
login. Remove them from `cmd/app/router.go`, or put them behind a login:

| Route                      | Lets anyone                        |
| -------------------------- | ---------------------------------- |
| `POST /api/posts`          | fill your [database](database.md)  |
| `GET /api/posts`           | read every post                    |
| `POST /api/send`           | send [email](email.md) as you      |
| `POST /api/storage/upload` | fill your [bucket](storage.md)     |
| `GET /api/storage`         | list your files                    |
| `POST /api/jobs/example`   | start [jobs](jobs.md)              |

### Remove the posts

The example for posts also has a table. To remove all of it:

1. Run `make db.down` to drop the table. Do this first: it needs the migration.
2. Delete `00001_posts.sql`, `posts.sql`, `post_handler.go` and the folder
   `cmd/app/repo`.
3. In `router.go`, delete the routes for posts. If nothing else uses `queries`,
   delete it too, and the import of `repo`.
4. If you have queries of your own, run `make sqlc` to write `repo` again.

`make db.down` undoes only the last migration. If you have added others, or
released the app, write a new migration that drops the table, and keep the old one.

## Choose who may call the API

In `cmd/app/router.go`, `cors.Default()` lets any site call the API. Replace it
with your own allowed origins.

## Set the environment

`ENVIRONMENT` must be `production`, or another name such as `staging`. An app
without it counts as development. Then:

- email, files and [secrets](secrets.md) use local files, not the real services
- the [dashboards](dashboards.md) run
- the app listens on its own machine only

Set `GIN_MODE=release` too.

The image sets both, so you need to do this only if you run the program without
it.

## Keep secrets out of the image

Do not copy `.env` or a password into the image. Let the host pass them in. On
Google Cloud, they come from the [secret manager](secrets.md).

## Run the migrations first

On Google Cloud, `make deploy` sees to the migrations. On your own server, run
them before each release, since the app does not do it when it starts. Write them
so that [the old version can live with them](database.md#change-a-table).

## Choose where it runs

The first two need `--cloud gcp`, which you pass
[when you create the project](new.md#the-cloud).

| You want                                     | Read                                 |
| -------------------------------------------- | ------------------------------------ |
| servers made for you, and `make deploy`      | [Google Cloud](gcp.md)               |
| the same, with no database server to pay for | [SQLite in a cloud](sqlite-cloud.md) |
| to run the image or the program yourself     | [Your own server](server.md)         |
