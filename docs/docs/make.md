---
title: Make commands
description: Every command in a project's Makefile.
---

Run these in your project. Some exist only if you chose the part they need.
Run `make` alone to list the ones you have.

## Start

`make setup` gets a fresh clone ready to run. It copies `.env.example` to `.env`
if you have none, starts the containers, generates the code and runs the
migrations. It is safe to run again.

## Work

| Command         | Does                                       |
| --------------- | ------------------------------------------ |
| `make dev`      | runs the app and restarts it when you save |
| `make run`      | runs the app once                          |
| `make build`    | builds `bin/app`                           |
| `make templ`    | turns templ files into Go                  |
| `make sqlc`     | turns SQL queries into Go                  |
| `make generate` | does both                                  |
| `make clean`    | deletes `bin` and the coverage files       |

Every command that compiles the app runs `make templ` first. Run `make sqlc`
yourself when you change a query.

## Test

| Command              | Does                                |
| -------------------- | ----------------------------------- |
| `make test`          | runs the tests                      |
| `make test.watch`    | runs them again when a file changes |
| `make test.verbose`  | runs them and prints all output     |
| `make test.race`     | runs them and looks for data races  |
| `make test.coverage` | writes `coverage.html`              |

`make test.race` needs a C compiler.

## Check

| Command            | Does                                                                  |
| ------------------ | --------------------------------------------------------------------- |
| `make audit`       | checks modules and format, then runs vet, staticcheck and govulncheck |
| `make tidy`        | tidies `go.mod` and formats the code                                  |
| `make ci`          | generates the code, then runs `audit`, `test` and `build`             |
| `make tools.check` | tells you if Podman, Docker or Compose is missing                     |

Your CI needs only Go, `make` and one line: `make ci`. A project with git has a
GitHub workflow that runs it.

`make audit` fails when a module or your version of Go has a known hole that the
app can reach. It names the version that fixes it. Run `go get` with that
version, or update Go.

## Tools

Go fetches and runs the tools, so you install none of them. `go.tool.mod` pins
their versions, and everyone on the project gets the same ones. `templ` is
pinned in `go.mod` instead, since it must match the library the app uses.

| Command             | Does                                     |
| ------------------- | ---------------------------------------- |
| `make tools.update` | moves the tools to their newest versions |

The first run of a tool is slow, because Go has to build it. sqlc can take a
minute.

## Database

| Command          | Does                                  |
| ---------------- | ------------------------------------- |
| `make db`        | lists the migrations and what has run |
| `make db.up`     | runs new migrations                   |
| `make db.down`   | undoes the last one                   |
| `make db.reset`  | undoes them all, then runs them again |
| `make db.create` | creates an empty database             |
| `make db.drop`   | deletes the database **and its data** |

`db.create` and `db.drop` work on the database in the container. With SQLite
they work on the file, such as `acme_dev.db`.

## Containers

| Command             | Does                                         |
| ------------------- | -------------------------------------------- |
| `make devenv.up`    | starts the database                          |
| `make devenv.logs`  | follows its log                              |
| `make devenv.down`  | removes it and keeps its data                |
| `make devenv.reset` | removes it **and its data**                  |
| `make docker.build` | builds the app's image                       |
| `make docker.run`   | runs the image on port 8080 with your `.env` |

The `devenv` commands need Postgres, MySQL or MariaDB. The `docker` ones are in
every project but one with SQLite and no cloud, which has no `Dockerfile`.

## Cloud

| Command            | Does                                                       |
| ------------------ | ---------------------------------------------------------- |
| `make deploy`      | builds the image, runs the migrations and releases the app |
| `make cloud.check` | tells you if a setting or the cloud's command is missing   |

These exist only with [`--cloud gcp`](gcp.md). Run `make infra.init` and `make
infra.apply` once before the first deploy. Add `DEPLOY_ENV=staging` to any of
these, or to the commands below, to use another environment.

With SQLite, `make deploy` [works in another way](sqlite-cloud.md#deploy).

## Infrastructure

| Command              | Does                                                                                   |
| -------------------- | -------------------------------------------------------------------------------------- |
| `make infra.init`    | turns on Google's services, makes a bucket for OpenTofu's state and gets its providers |
| `make infra.fmt`     | formats the code in `infra`                                                            |
| `make infra.check`   | checks the format and the code                                                         |
| `make infra.plan`    | shows what would change                                                                |
| `make infra.apply`   | makes the changes, after you confirm                                                   |
| `make infra.destroy` | deletes **everything it made**, after you confirm                                      |

These exist only with [`--cloud gcp`](gcp.md), and need [OpenTofu](install.md#tools).
`make ci` does not run them.
