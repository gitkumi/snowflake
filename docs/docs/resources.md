---
title: Generate a resource
nav: Resources
description: Write a migration, queries, a service and HTTP handlers with one command, then connect the routes.
---

```sh
snowflake gen resource Post posts title:string body:text published:bool
```

Run it in the root of a project that has a [database](database.md). It reads
the module name from `go.mod` and the database from `sqlc.yaml`.

It writes:

| File                                      | Holds                                |
| ----------------------------------------- | ------------------------------------ |
| `cmd/app/sql/migrations/<time>_posts.sql` | the table                            |
| `cmd/app/sql/queries/posts.sql`           | list, get, create, update and delete |
| `cmd/app/service/post_service.go`         | a service that runs the queries      |
| `cmd/app/handlers/post_handler.go`        | the handlers and their routes        |

Then it runs `sqlc generate`, which writes `cmd/app/repo`. If a file is there
already, it stops and writes nothing.

## Names

Give the name of one, then the name of the table:

```sh
snowflake gen resource BlogPost blog_posts title:string
```

- The table must be the plural of the name. sqlc makes `BlogPost` from
  `blog_posts`, and the service looks for that type. `Cat kitties` will not
  compile.
- The table and the fields are in `snake_case`.
- Words that SQL keeps for itself, such as `order`, are refused. `orders` is
  fine.

## Fields

Write each field as `name:type`.

| Type        | Go          | Postgres           | MySQL, MariaDB | SQLite     |
| ----------- | ----------- | ------------------ | -------------- | ---------- |
| `string`    | `string`    | `TEXT`             | `VARCHAR(255)` | `TEXT`     |
| `text`      | `string`    | `TEXT`             | `TEXT`         | `TEXT`     |
| `int`       | `int64`     | `INTEGER`          | `INT`          | `INTEGER`  |
| `bigint`    | `int64`     | `BIGINT`           | `BIGINT`       | `INTEGER`  |
| `bool`      | `bool`      | `BOOLEAN`          | `BOOLEAN`      | `BOOLEAN`  |
| `float`     | `float64`   | `DOUBLE PRECISION` | `FLOAT`        | `REAL`     |
| `timestamp` | `time.Time` | `TIMESTAMP`        | `DATETIME`     | `DATETIME` |

> [!IMPORTANT] The first field is required
> Only the first field is `NOT NULL`. The rest can be null, and are pointers in
> Go. Put the field every row must have first, or edit the migration before you
> run it, then run `make sqlc` and fix the handler to match.

A required `int` is `int32` in Go on every database but SQLite.

Every table also gets `id`, `created_at` and `updated_at`. The database keeps
`updated_at` current.

## Connect the routes

Snowflake does not edit your router. It prints what to add to
`cmd/app/router.go`, and leaves out what is there:

```go
queries := repo.New(s.db)
postService := service.NewPostService(queries)
handlers.RegisterPostRoutes(api, postService)
```

Put it at the end of `newRouter`, above `return router`. Then create the table:

```sh
make db.up
```

## Routes

| Route                   | Does         | Answers                 |
| ----------------------- | ------------ | ----------------------- |
| `GET /api/posts`        | lists posts  | 200                     |
| `GET /api/posts/:id`    | gets one     | 200, or 404             |
| `POST /api/posts`       | creates one  | 201, or 400             |
| `PUT /api/posts/:id`    | replaces one | 200, or 400 or 404      |
| `DELETE /api/posts/:id` | deletes one  | 204, even if it is gone |

A resource with no fields has no `PUT`.

> [!WARNING] PUT replaces the whole row
> A field you leave out becomes null. Send every field you want to keep.

An answer holds the row under `data`, or a message under `error`:

```json
{ "error": "post not found" }
```

The routes have no login and no checks beyond the required field. Add both
before you go live.

## Pages

A list starts with the newest row and returns ten. Pass `limit` for more, up
to 100. Any other number gives you ten.

```sh
curl 'localhost:8080/api/posts?limit=2'
```

```json
{ "data": [{ "id": 3 }, { "id": 2 }], "next_cursor": 2 }
```

Pass `next_cursor` as `cursor` to get the next page. It is null on the last
one:

```sh
curl 'localhost:8080/api/posts?limit=2&cursor=2'
```

## Only the migration

```sh
snowflake gen migration Post posts title:string body:text
```

This takes the same arguments and writes only the `CREATE TABLE` migration. To
change a table that exists, [write the migration yourself](database.md#change-a-table).
