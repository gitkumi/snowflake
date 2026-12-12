---
title: Snowflake
nav: Overview
template: top
start: docs/install
description: Start a Go web app with the parts you pick.
---

Snowflake writes a Go web app for you. You choose the database, the job queue,
email, file storage and HTML. It writes the code, builds it and leaves you with
a project that runs.

The code is yours. Nothing in it imports Snowflake.

## Create an app

```sh
go install github.com/gitkumi/snowflake@latest
snowflake run acme -d sqlite3
```

Or run `snowflake new` and answer the questions. See
[Create a project](docs/new.md).

## Add a resource

```sh
cd acme
snowflake gen resource Post posts title:string body:text
```

That writes a migration, the queries, a service and the HTTP handlers. See
[Generate a resource](docs/resources.md).

## What it uses

| Part       | Package                                                  |
| ---------- | -------------------------------------------------------- |
| HTTP       | [Gin](https://gin-gonic.com)                             |
| Queries    | [sqlc](https://sqlc.dev)                                 |
| Migrations | [goose](https://github.com/pressly/goose)                |
| Jobs       | [Absurd](https://github.com/earendil-works/absurd)       |
| Email      | [go-mail](https://github.com/wneessen/go-mail)           |
| Storage    | [AWS SDK for Go](https://github.com/aws/aws-sdk-go-v2)   |
| HTML       | [templ](https://templ.guide)                             |
| Reload     | [air](https://github.com/air-verse/air)                  |
| Tests      | [gotestsum](https://github.com/gotestyourself/gotestsum) |

The shape of the server comes from Mat Ryer's
[How I write HTTP services in Go after 13 years](https://grafana.com/blog/how-i-write-http-services-in-go-after-13-years/).
