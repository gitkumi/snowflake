# Snowflake

Yet another Go application generator.

Read the docs at [snowflake.zerousers.com](https://snowflake.zerousers.com).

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
```

## Docs

The docs live in [`docs/`](docs/index.md). [Elysium](https://elysium.zerousers.com)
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

The docs list [the packages that projects use](https://snowflake.zerousers.com/#what-it-uses),
and which part brings each one.

## Inspired by

https://grafana.com/blog/how-i-write-http-services-in-go-after-13-years/
