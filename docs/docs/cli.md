---
title: Commands
description: Every snowflake command, its arguments and its flags.
---

Add `--help` to any command to see its flags.

## snowflake new

```sh
snowflake new
```

Asks what you want, then [creates the project](new.md). It takes no flags.

## snowflake run

```sh
snowflake run <name> [flags]
```

Creates a project without asking.

| Flag                      | Sets                                                | Default     |
| ------------------------- | --------------------------------------------------- | ----------- |
| `-d`, `--database`        | `none`, `sqlite3`, `postgres`, `mysql` or `mariadb` | `none`      |
| `--kvs`                   | `none`, `redis` or `valkey`                         | `none`      |
| `--jobs`                  | `none` or `absurd`; needs Postgres                  | `none`      |
| `--smtp`                  | adds [email](email.md)                              | off         |
| `--storage`               | adds [storage](storage.md)                          | off         |
| `--templ`                 | adds [HTML](html.md)                                | off         |
| `--dev-db-dashboard`      | adds the [database dashboard](dashboards.md)        | off         |
| `--dev-mailbox-dashboard` | adds the [mailbox dashboard](dashboards.md)         | off         |
| `--dev-storage-dashboard` | adds the [storage dashboard](dashboards.md)         | off         |
| `-c`, `--container`       | `podman` or `docker`                                | `podman`    |
| `-o`, `--output`          | the folder to create the project in                 | this folder |
| `--git`                   | makes a git repository; `--git=false` does not      | on          |
| `--quiet`                 | prints less                                         | off         |

## snowflake gen resource

```sh
snowflake gen resource <Name> <plural> [field:type ...]
```

Writes a migration, queries, a service and handlers. Run it in the project's
root. See [Generate a resource](resources.md).

Field types: `string`, `text`, `int`, `bigint`, `bool`, `float`, `timestamp`.

`-q` or `--quiet` prints less, and hides the lines to add to your router.

## snowflake gen migration

```sh
snowflake gen migration <Name> <plural> [field:type ...]
```

Writes only the migration. It takes the same arguments and `-q`.

## snowflake version

```sh
snowflake version
```

Prints the version.
