---
title: Make commands
description: Every command in a project's Makefile.
---

Run these in your project. Some exist only if you chose the part they need.

## Work

| Command      | Does                                       |
| ------------ | ------------------------------------------ |
| `make dev`   | runs the app and restarts it when you save |
| `make run`   | runs the app once                          |
| `make build` | builds `bin/app`                           |
| `make templ` | turns templ files into Go                  |
| `make sqlc`  | turns SQL queries into Go                  |

## Test

| Command              | Does                                |
| -------------------- | ----------------------------------- |
| `make test`          | runs the tests                      |
| `make test.watch`    | runs them again when a file changes |
| `make test.verbose`  | runs them and prints all output     |
| `make test.coverage` | writes `coverage.html`              |

## Check

| Command              | Does                                                                  |
| -------------------- | --------------------------------------------------------------------- |
| `make audit`         | checks modules and format, then runs vet, staticcheck and govulncheck |
| `make tidy`          | tidies `go.mod` and formats the code                                  |
| `make tools.install` | installs the tools the project needs                                  |
| `make tools.check`   | names a tool you lack                                                 |

## Database

| Command          | Does                                  | For                      |
| ---------------- | ------------------------------------- | ------------------------ |
| `make db`        | lists the migrations and what has run | any database             |
| `make db.up`     | runs new migrations                   | any database             |
| `make db.down`   | undoes the last one                   | any database             |
| `make db.reset`  | undoes them all, then runs them again | any database             |
| `make db.create` | creates the database in the container | Postgres, MySQL, MariaDB |
| `make db.drop`   | drops the database in the container   | Postgres, MySQL, MariaDB |

## Containers

| Command             | Does                                         |
| ------------------- | -------------------------------------------- |
| `make devenv.up`    | starts the database and key-value store      |
| `make devenv.logs`  | follows their logs                           |
| `make devenv.down`  | removes them **and their data**              |
| `make docker.build` | builds the app's image                       |
| `make docker.run`   | runs the image on port 8080 with your `.env` |
