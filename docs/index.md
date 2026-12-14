---
title: Snowflake
nav: Overview
template: top
start: docs/install
description: Yet another Go application generator.
---

Snowflake bootstraps your project. You pick the parts and it does the wiring. The code is yours from then on:
it does not depend on Snowflake.

## What you get

Every app has a server with a health check, logs, checked settings and a clean
stop. Add only the parts you need:

- a [database](docs/database.md), with migrations and Go code made from your SQL
- [pages](docs/html.md) in templ, with static files
- [jobs](docs/jobs.md) that run in the background
- [email](docs/email.md) over SMTP
- [file storage](docs/storage.md) in Google Cloud Storage or S3
- [dashboards](docs/dashboards.md) to look at all this while you develop
- what it takes to run on [Google Cloud](docs/gcp.md): code that makes the servers, a
  place for [secrets](docs/secrets.md) and one command to deploy

On your machine, email, files and secrets stay in local files, so you need no
accounts to start.

## Create an app

```sh
go install github.com/gitkumi/snowflake@latest
snowflake run acme -d sqlite3
cd acme
make setup
make dev
```

It takes a few minutes the first time, because Go has to build the tools. Or run
`snowflake new` and answer the questions.

A project with a database starts with a small API for posts. In another terminal,
create one and list them all:

```sh
curl localhost:8080/api/posts -d '{"title":"Hello","body":"My first post."}'
curl localhost:8080/api/posts
```

Then [add a feature](docs/add-feature.md) of your own.

## Where to go next

| To                              | Read                                                   |
| ------------------------------- | ------------------------------------------------------ |
| add a table, queries and routes | [Add a feature](docs/add-feature.md)                   |
| choose the parts                | [Create a project](docs/new.md)                        |
| find your way around the code   | [Project layout](docs/layout.md)                       |
| put the app online              | [Before you go live](docs/go-live.md)                  |
| look up a command or setting    | [Make commands](docs/make.md), [Settings](docs/env.md) |

## What it uses

Your app gets only the packages that its parts need.

| To                          | It uses                                                              | Comes with                 |
| --------------------------- | -------------------------------------------------------------------- | -------------------------- |
| serve HTTP                  | [Gin](https://gin-gonic.com)                                         | every app                  |
| run tests                   | [gotestsum](https://github.com/gotestyourself/gotestsum)             | every app                  |
| rebuild when you save       | [air](https://github.com/air-verse/air)                              | every app                  |
| turn SQL into Go            | [sqlc](https://sqlc.dev)                                             | a database                 |
| run migrations              | [goose](https://github.com/pressly/goose)                            | a database                 |
| write HTML                  | [templ](https://templ.guide)                                         | pages                      |
| run jobs                    | [Absurd](https://github.com/earendil-works/absurd)                   | jobs                       |
| send email                  | [go-mail](https://github.com/wneessen/go-mail)                       | email                      |
| store files in S3           | [AWS SDK for Go](https://github.com/aws/aws-sdk-go-v2)               | storage, without a cloud   |
| store files in Google Cloud | [Google Cloud for Go](https://github.com/googleapis/google-cloud-go) | storage, with Google Cloud |
| read secrets                | [Google Cloud for Go](https://github.com/googleapis/google-cloud-go) | Google Cloud               |
| set up servers              | [OpenTofu](https://opentofu.org)                                     | Google Cloud               |
| back up SQLite              | [Litestream](https://litestream.io)                                  | SQLite on Google Cloud     |

The shape of the server comes from Mat Ryer's
[How I write HTTP services in Go after 13 years](https://grafana.com/blog/how-i-write-http-services-in-go-after-13-years/).

## License

Snowflake is open source under the
[MIT license](https://github.com/gitkumi/snowflake/blob/master/LICENSE). The code is
[on GitHub](https://github.com/gitkumi/snowflake).
