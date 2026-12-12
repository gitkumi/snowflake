---
title: Errors
description: What common errors mean and how to fix them.
---

## Undefined templ names

```text
internal/html/ui/button_templ.go:62:30: undefined: templ.RenderAttributes
```

Your `templ` program is older than the library in the new project. Update it,
delete the half-made project and create it again:

```sh
go install github.com/a-h/templ/cmd/templ@latest
rm -rf acme
```

If you use a version manager such as asdf, refresh its shims as well.

## A program is not in PATH

```text
templ is not installed or not found in PATH
```

[Install the tool](install.md#tools) it names, and check that
`$(go env GOPATH)/bin` is in your `PATH`.

## Files would be overwritten

```text
acme already contains files that would be overwritten: go.mod, Makefile
```

The folder holds a project, or half of one from a run that failed. Pick another
name, or delete the folder if you do not need it.

## sqlc.yaml not found

```text
sqlc.yaml not found - is this a Snowflake project with a database?
```

Run `snowflake gen` in the project's root. If you are there, the project has no
database. Create one with `-d`.

## A migration already exists

```text
migration 20261212204312_posts.sql already exists
```

You have generated this table before. To change it,
[write a migration](database.md#change-a-table). To start again, delete the
files listed in [Generate a resource](resources.md) first. If you have run the
migration, undo it with `make db.down` before you delete it.

## Undefined repo type

```text
cmd/app/service/cat_service.go:17:71: undefined: repo.Cat
```

There are two causes:

- sqlc has not run. Install it and run `make sqlc`.
- The table is not the plural of the name. See [Names](resources.md#names).

## ping database

```text
fatal: create DB: ping database: ...
```

The app cannot reach the database. Start it with `make devenv.up` and check
`DATABASE_CONN_STRING` in `.env`.

If another program has the port, the container will not start. Stop that program,
or change the port in both `devenv.yaml` and `.env`.

## no such table

The table is in a migration that has not run. Run `make db.up`.
