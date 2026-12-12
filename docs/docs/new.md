---
title: Create a project
description: Create a project by answering questions or by passing flags, and what Snowflake does along the way.
---

There are two ways to create a project. Both can make the same one.

## Answer questions

```sh
snowflake new
```

It asks for:

1. the path, such as `./acme`; the last part is the project's name
2. the database
3. the key-value store
4. the job processor, if you chose Postgres
5. git, email, storage and HTML
6. the dev dashboards, if you chose a part that has one
7. Podman or Docker

## Pass flags

```sh
snowflake run acme -d postgres --kvs valkey --jobs absurd --smtp --templ
```

Use this in scripts. `-o` sets the parent folder, so `-o ~/code` creates
`~/code/acme`. [Commands](cli.md#snowflake-run) lists every flag.

## Choose the parts

| Part                                | Flag                      | Choices                                           |
| ----------------------------------- | ------------------------- | ------------------------------------------------- |
| [Database](database.md)             | `-d`                      | `none`, `sqlite3`, `postgres`, `mysql`, `mariadb` |
| [Key-value store](key-value.md)     | `--kvs`                   | `none`, `redis`, `valkey`                         |
| [Jobs](jobs.md)                     | `--jobs`                  | `none`, `absurd`                                  |
| [Email](email.md)                   | `--smtp`                  |                                                   |
| [Storage](storage.md)               | `--storage`               |                                                   |
| [HTML](html.md)                     | `--templ`                 |                                                   |
| [Database dashboard](dashboards.md) | `--dev-db-dashboard`      |                                                   |
| [Mailbox dashboard](dashboards.md)  | `--dev-mailbox-dashboard` |                                                   |
| [Storage dashboard](dashboards.md)  | `--dev-storage-dashboard` |                                                   |
| Container tool                      | `-c`                      | `podman`, `docker`                                |

Some parts need others:

- Jobs need Postgres. With another database, Snowflake drops `--jobs` and does
  not tell you.
- A dashboard needs its part. Without `--smtp`, Snowflake drops
  `--dev-mailbox-dashboard` in the same way.
- Any dashboard turns on HTML.

## What happens

Snowflake:

1. writes the files
2. runs `go mod init` with the project's name
3. runs `templ generate`, if you chose HTML
4. runs `go mod tidy`
5. formats the code
6. runs `make build`
7. makes a git repository and commits, unless you pass `--git=false`

The project's name is also its Go module. To use a longer path, such as
`github.com/you/acme`, change it in `go.mod` and in every import.

Snowflake does not overwrite files. If one it needs to write is there, it
stops and names it. Other files can stay, so you can create a project in a
fresh clone.

If a step fails, the files stay where they are. Fix the cause, delete the
folder and run the command again.
