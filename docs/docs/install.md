---
title: Install
description: Install Snowflake and the tools its projects need.
---

```sh
go install github.com/gitkumi/snowflake@latest
snowflake version
```

Go puts the program in `$(go env GOPATH)/bin`. Add that folder to your `PATH`
if the shell cannot find `snowflake`.

You can also download a program for Linux, macOS or Windows from
[the releases page](https://github.com/gitkumi/snowflake/releases).

## Tools

Snowflake calls other programs. Which ones you need depends on what you pick.

| Tool                           | Needed for                                      |
| ------------------------------ | ----------------------------------------------- |
| Go 1.26 or later               | every project                                   |
| `make`                         | every project                                   |
| `templ`                        | [HTML](html.md) and [dashboards](dashboards.md) |
| `sqlc`                         | [resources](resources.md)                       |
| `air`                          | `make dev`                                      |
| `gotestsum`                    | `make test`                                     |
| Podman or Docker, with Compose | Postgres, MySQL, MariaDB, Redis and Valkey      |

Install `templ` before you create a project that uses it, since Snowflake runs
it to build the project:

```sh
go install github.com/a-h/templ/cmd/templ@latest
```

Every project can install the rest. Run this inside it:

```sh
make tools.install
```

> [!WARNING] Keep templ up to date
> A new project takes the latest templ library. If your `templ` program is
> older, the build can fail. See [Errors](errors.md#undefined-templ-names).
