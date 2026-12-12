---
title: Database
description: Run the database, write migrations and query it with sqlc.
---

```sh
snowflake run acme -d postgres
```

| Choice     | Server in `devenv.yaml` | Go driver                        |
| ---------- | ----------------------- | -------------------------------- |
| `none`     | none                    | none                             |
| `sqlite3`  | none; it is a file      | `github.com/mattn/go-sqlite3`    |
| `postgres` | Postgres 18             | `github.com/jackc/pgx/v5/stdlib` |
| `mysql`    | MySQL 9.7               | `github.com/go-sql-driver/mysql` |
| `mariadb`  | MariaDB 12.3            | `github.com/go-sql-driver/mysql` |

The SQLite driver needs a C compiler.

`none` is the default. The project then has no migrator, no sqlc and no `make db`
commands. [Jobs](jobs.md) and the [database dashboard](dashboards.md) need a
database, so you cannot add them.

## Start it

```sh
make setup
```

This starts the containers, waits until they are ready and runs the migrations.
SQLite needs no container: it keeps its data in `acme_dev.db`.

The containers listen on this machine only. If another project has the port,
change `DB_PORT` in `.env`; the app and the container both read it.

To start the containers alone, run `make devenv.up`. To stop them and keep the
data, run `make devenv.down`.

`DATABASE_CONN_STRING` in `.env` says where the database is. It matches the
container from the start.

> [!CAUTION] devenv.reset deletes your data
> `make devenv.reset` removes the containers and their volumes. Use it to start
> again from nothing.

## Migrations

Migrations are [goose](https://github.com/pressly/goose) files in
`cmd/app/sql/migrations`.

`make db.up` runs the new ones, and `make db` lists what has run.
[Make commands](make.md#database) has the rest.

A new project has one, `00001_posts.sql`. It makes the table for the
[example API](layout.md#the-example).

### Create a table

Add a file to `cmd/app/sql/migrations`. Start its name with the time, so that
goose runs the files in order:

```sql
-- cmd/app/sql/migrations/20261212080000_authors.sql

-- +goose Up
CREATE TABLE authors (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  bio TEXT,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
DROP TABLE authors;
```

This is for SQLite. Other databases write some columns in another way:

| Column       | Postgres                | MySQL, MariaDB                      |
| ------------ | ----------------------- | ----------------------------------- |
| `id`         | `BIGSERIAL PRIMARY KEY` | `BIGINT AUTO_INCREMENT PRIMARY KEY` |
| `created_at` | `TIMESTAMPTZ`           | `DATETIME`                          |

Then run it:

```sh
make db.up
```

### Change a table

Add another file. Do not edit one that has run:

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

In production, the old version of the app may run for a moment after the
migrations, so write migrations that it can live with. Drop a column one release
after the code stops using it.

## Queries

Write SQL in `cmd/app/sql/queries`, and [sqlc](https://docs.sqlc.dev) turns it
into Go:

```sql
-- name: ListNewestPosts :many
SELECT * FROM posts
ORDER BY id DESC
LIMIT 10;
```

```sh
make sqlc
```

```go
posts, err := queries.ListNewestPosts(ctx)
```

sqlc reads the migrations for the schema, so write the migration first. A
column that can be null becomes a pointer if it holds text, a number, a boolean
or a time, or a UUID in Postgres. For other types, add an override to
`sqlc.yaml`.

## SQLite

The app turns on two things that SQLite leaves off: a write-ahead log, so that
reads go on during a write, and foreign keys. To choose for yourself, set them in
`DATABASE_CONN_STRING`:

```sh
DATABASE_CONN_STRING=acme_dev.db?_foreign_keys=off
```

> [!WARNING]
> With foreign keys on, dropping a table deletes the rows that point to it if
> they say `ON DELETE CASCADE`. Take care in a migration that rebuilds a table.

On Google Cloud, SQLite needs no server but runs in another way. Read
[SQLite in a cloud](sqlite-cloud.md) before you choose it.
