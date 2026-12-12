---
title: Database
description: Run the database, write migrations and query it with sqlc.
---

```sh
snowflake run acme -d postgres
```

| Choice     | Server in `devenv.yaml` | Go driver                        |
| ---------- | ----------------------- | -------------------------------- |
| `sqlite3`  | none; it is a file      | `github.com/mattn/go-sqlite3`    |
| `postgres` | Postgres 17             | `github.com/jackc/pgx/v5/stdlib` |
| `mysql`    | MySQL 8.0               | `github.com/go-sql-driver/mysql` |
| `mariadb`  | MariaDB 11              | `github.com/go-sql-driver/mysql` |

The SQLite driver needs a C compiler.

## Start it

```sh
make devenv.up
make db.up
```

`make devenv.up` starts the containers and waits until they are ready. SQLite
needs no container: it keeps its data in `acme_dev.db`, so run only
`make db.up`.

`DATABASE_CONN_STRING` in `.env` says where the database is. It matches the
container from the start.

> [!CAUTION] devenv.down deletes your data
> `make devenv.down` removes the containers and their volumes. To stop them and
> keep the data, run `podman compose -f devenv.yaml stop`, or the same with
> `docker`.

## Migrations

Migrations are [goose](https://github.com/pressly/goose) files in
`cmd/app/sql/migrations`.

| Command         | Does                                  |
| --------------- | ------------------------------------- |
| `make db`       | lists the migrations and what has run |
| `make db.up`    | runs the new ones                     |
| `make db.down`  | undoes the last one                   |
| `make db.reset` | undoes them all, then runs them again |

The migrator embeds the files, so you can build `./cmd/migrator` and run it on
a server without them.

## Change a table

Add a file by hand. Start its name with the time, as the others do:

```sql
-- cmd/app/sql/migrations/20261212090000_add_slug_to_posts.sql

-- +goose Up
ALTER TABLE posts ADD COLUMN slug TEXT;

-- +goose Down
ALTER TABLE posts DROP COLUMN slug;
```

Then run it and update the Go code:

```sh
make db.up
make sqlc
```

## Queries

Write SQL in `cmd/app/sql/queries`, and [sqlc](https://docs.sqlc.dev) turns it
into Go:

```sql
-- name: ListPublishedPosts :many
SELECT * FROM posts
WHERE published = TRUE
ORDER BY id DESC;
```

```sh
make sqlc
```

```go
posts, err := queries.ListPublishedPosts(ctx)
```

sqlc reads the migrations for the schema, so write the migration first. A
column that can be null becomes a pointer.
