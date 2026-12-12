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

| Tool                           | Needed for                                                                 |
| ------------------------------ | -------------------------------------------------------------------------- |
| Go 1.27 or later               | every project                                                              |
| `make`                         | every project                                                              |
| Podman or Docker, with Compose | Postgres, MySQL and MariaDB                                                |
| Podman or Docker               | [Google Cloud](gcp.md), or an [image](server.md#build-an-image) of the app |
| A C compiler                   | SQLite                                                                     |
| OpenTofu 1.10 or later         | [Google Cloud](gcp.md)                                                     |
| `gcloud`                       | [Google Cloud](gcp.md)                                                     |

You need the tools for Google Cloud only when you deploy. Go fetches the rest,
such as `templ`, `sqlc` and `air`, at
[versions pinned in the project](make.md#tools).
