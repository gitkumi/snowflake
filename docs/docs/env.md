---
title: Settings
description: Every environment variable the app reads, and how to add your own.
---

The app reads environment variables. It loads `.env` first, if there is one,
but a variable that is already set wins.

If a setting is missing or makes no sense, the app does not start, and it names
every one to fix.

On Google Cloud, the app does not see your `.env`. The code in `infra/` passes it
the settings it needs.

Git ignores `.env`. After a fresh clone, copy the example:

```sh
cp .env.example .env
```

## App

| Variable      | Sets                                                                                                                                                       | Default                                       |
| ------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------- |
| `ENVIRONMENT` | `development` and `test` use stand-ins for outside services and show the dashboards; any other name, such as `production` or `staging`, uses the real ones | `development`                                 |
| `PORT`        | the port to listen on                                                                                                                                      | `8080`                                        |
| `LISTEN_HOST` | the address to listen on; `0.0.0.0` is all of them                                                                                                         | `localhost` in development and test, else all |
| `BASE_URL`    | the host in the log at start and, in development, in the addresses of stored files                                                                         | `localhost`                                   |
| `LOG_LEVEL`   | `debug`, `info`, `warn` or `error`                                                                                                                         | `debug` in development and test, else `info`  |
| `GIN_MODE`    | `debug`, `release` or `test`                                                                                                                               | `debug`                                       |

In development and test, the log is colored text. Elsewhere it is JSON.

## Database

| Variable               | Sets                                        |
| ---------------------- | ------------------------------------------- |
| `DATABASE_CONN_STRING` | where the database is, as below             |
| `DATABASE_MAX_CONNS`   | the most connections to open; 10 unless set |
| `DB_PORT`              | the port of its container                   |

For a project named `acme`, `.env` starts with one of these:

```sh
# SQLite
DATABASE_CONN_STRING=acme_dev.db
# Postgres, with DB_PORT=5432
DATABASE_CONN_STRING=user=postgres password=postgres dbname=acme host=localhost port=${DB_PORT} sslmode=disable
# MySQL, with DB_PORT=3306
DATABASE_CONN_STRING=mysql:mysql@tcp(localhost:${DB_PORT})/acme?parseTime=true
# MariaDB, with DB_PORT=3306
DATABASE_CONN_STRING=mariadb:mariadb@tcp(localhost:${DB_PORT})/acme?parseTime=true
```

`${DB_PORT}` works in `.env` only. Where you set the variable another way, write
the port itself.

Keep `parseTime=true` for MySQL and MariaDB, or Go cannot read their dates.

With [SQLite in a cloud](sqlite-cloud.md), the image sets
`DATABASE_CONN_STRING`, and `DATABASE_BUCKET` names the bucket that holds the
database. `./start` reads it, not the app.

## Jobs

| Variable          | Sets                                                                  | Default   |
| ----------------- | --------------------------------------------------------------------- | --------- |
| `JOBS_QUEUE_NAME` | the queue to use                                                      | `default` |
| `APP_ROLE`        | what this process runs: `all`, `web` or `worker`; see [Jobs](jobs.md) | `all`     |

Run `make db.up` after you change the queue, to create the new one.

## Email

In development and test, the app sends no email and uses only `SMTP_FROM`.

| Variable        | Sets                           |
| --------------- | ------------------------------ |
| `SMTP_HOST`     | the mail server                |
| `SMTP_PORT`     | its port, often 587            |
| `SMTP_USERNAME` | the user name, if it takes one |
| `SMTP_PASSWORD` | the password                   |
| `SMTP_FROM`     | the address email is from      |

## Storage

The app does not use these in development or test. With `--cloud gcp`:

| Variable     | Sets       |
| ------------ | ---------- |
| `GCS_BUCKET` | the bucket |

Otherwise:

| Variable          | Sets                                 |
| ----------------- | ------------------------------------ |
| `S3_ACCESS_KEY`   | the access key                       |
| `S3_SECRET_KEY`   | the secret key                       |
| `S3_REGION`       | the region                           |
| `S3_BUCKET`       | the bucket                           |
| `S3_ENDPOINT_URL` | the service's address; empty for AWS |

## Secrets

Only an app with [`--cloud gcp`](gcp.md#what-it-changes) has this. It is not used
in development or test; elsewhere, the app does not start without it.

| Variable               | Sets                                              |
| ---------------------- | ------------------------------------------------- |
| `GOOGLE_CLOUD_PROJECT` | the project that holds your [secrets](secrets.md) |

## Add your own

Add a field to `Vars` in `cmd/app/env/env.go` and read it in `Load`:

```go
type Vars struct {
	SiteName string
	// ...
}

func Load() (*Vars, error) {
	// ...
	vars := &Vars{
		SiteName: internalenv.GetEnvWithDefault("SITE_NAME", "Acme"),
		// ...
	}
	// ...
}
```

Use `intVar` for a number. If the app cannot run without the setting, add it to
the list in `Validate`.

`main.go` has the result as `vars`. Add the variable to `.env.example` so others
know it is there. On Google Cloud, [add it to `infra/`](gcp.md#add-a-setting) too.
