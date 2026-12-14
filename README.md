# Snowflake

Yet another Go application generator.

Read the docs at [snowflake.memomori.app](https://snowflake.memomori.app).

Features:
- Opinionated with the best practices.
- Simplicity with batteries.
- Idiomatic. Every Gopher loves that word.

## Installation

```sh
go install github.com/gitkumi/snowflake@latest
```

## Quick Start

Here is how to create an application.

```sh
# tui
snowflake new

# cli
snowflake run acme -d postgres

# to run on Google Cloud: adds the code for the servers and `make deploy`
snowflake run acme -d postgres --cloud gcp

# the same without a database server: SQLite in a bucket, kept there by Litestream
snowflake run acme -d sqlite3 --cloud gcp

# with your own module path
snowflake run acme -d postgres -m github.com/you/acme
```

See [what `--cloud gcp` changes](docs/docs/gcp.md#what-it-changes) in a project.

## Docs

The docs live in [`docs/`](docs/index.md). [Elysium](https://elysium.memomori.app)
builds them into `site/`:

```sh
make docs
```

## Development

```sh
make test                      # test the generator
make smoke FLAGS="-d sqlite3"  # generate a project, check it and start it
```

## Stack

The docs list [the packages that projects use](docs/index.md#what-it-uses), and
which part brings each one.

## Inspired by

https://grafana.com/blog/how-i-write-http-services-in-go-after-13-years/
