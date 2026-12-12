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
2. the Go module; leave it empty to use the name
3. the cloud; the questions after it offer only what works there
4. the database
5. the job processor, if you chose Postgres
6. git, email, storage and HTML
7. the dev dashboards, if you chose a part that has one
8. Podman or Docker

To leave a part out, pick None. It is the first choice wherever it appears.

## Pass flags

```sh
snowflake run acme -d postgres --jobs absurd --smtp --templ
```

Use this in scripts. The name may hold letters, digits, dots, hyphens and
underscores.

### Parts

| Flag                      | Adds                                           | Choices                                           |
| ------------------------- | ---------------------------------------------- | ------------------------------------------------- |
| `-d`, `--database`        | a [database](database.md)                      | `none`, `sqlite3`, `postgres`, `mysql`, `mariadb` |
| `--templ`                 | [HTML](html.md)                                |                                                   |
| `--jobs`                  | [jobs](jobs.md)                                | `none`, `absurd`                                  |
| `--smtp`                  | [email](email.md)                              |                                                   |
| `--storage`               | [storage](storage.md)                          |                                                   |
| `--dev-db-dashboard`      | the [database dashboard](dashboards.md)        |                                                   |
| `--dev-mailbox-dashboard` | the [mailbox dashboard](dashboards.md)         |                                                   |
| `--dev-storage-dashboard` | the [storage dashboard](dashboards.md)         |                                                   |
| `--dev-jobs-dashboard`    | the [jobs dashboard](dashboards.md)            |                                                   |
| `--cloud`                 | what it takes to run on [Google Cloud](gcp.md) | `none`, `gcp`                                     |

A part you do not ask for is left out: its code, its settings and its `make`
commands. `none` does the same, and is the default.

A database brings a small [example API](layout.md#the-example) too.

Some parts need others:

- Jobs need Postgres.
- A dashboard needs its part, as `--dev-mailbox-dashboard` needs `--smtp`.
- Any dashboard turns on HTML.
- Google Cloud works with every part but MariaDB.

If a part is missing or does not fit, Snowflake says so and writes nothing.

### The cloud

`--cloud` says where the app will run, and that changes the code you get. With
`--cloud gcp`, the project also has:

- `infra/`, which describes the servers, and `make infra.apply`, which makes them
- `make deploy`, which builds and releases the app
- `internal/secrets`, which reads [secrets](secrets.md)

Storage uses Google Cloud Storage and not S3, and SQLite keeps its file in a
bucket. [What it changes](gcp.md#what-it-changes) has the whole list.

Leave the flag out to run the app [on your own server](server.md). Choose now:
Snowflake cannot add a cloud to a project later.

### The project

| Flag                | Sets                                           | Default     |
| ------------------- | ---------------------------------------------- | ----------- |
| `-m`, `--module`    | the Go module, such as `github.com/you/acme`   | the name    |
| `-o`, `--output`    | the folder to create the project in            | this folder |
| `-c`, `--container` | `podman` or `docker`                           | `podman`    |
| `--git`             | makes a git repository; `--git=false` does not | on          |
| `--quiet`           | prints less                                    | off         |

With `-o ~/code`, the project goes in `~/code/acme`.

## What happens

Snowflake:

1. writes the files
2. runs `go mod init` with the project's name, or with `--module`
3. pins `templ` and runs it, if you chose HTML
4. pins the [other tools](make.md#tools) in `go.tool.mod`, and runs `sqlc` if you
   chose a database
5. runs `go mod tidy` and updates every package to its newest version
6. formats the code
7. runs `make build`
8. makes a git repository and commits, unless you pass `--git=false`

With git you also get `.github/workflows/ci.yml`, which runs `make ci` on GitHub
for each push and pull request.

Snowflake does not overwrite files. If one it needs to write is there, it
stops and names it. Other files can stay, so you can create a project in a
fresh clone.

If a step fails, the command exits with an error and the files stay where they
are. Fix the cause, delete the folder and run the command again.
