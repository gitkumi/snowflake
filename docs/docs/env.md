---
title: Settings
description: Every environment variable the app reads, and how to add your own.
---

The app reads environment variables. It loads `.env` first, if there is one,
but a variable that is already set wins.

Git ignores `.env`. After a fresh clone, copy the example:

```sh
cp .env.example .env
```

## App

| Variable      | Sets                                                    | Default       |
| ------------- | ------------------------------------------------------- | ------------- |
| `ENVIRONMENT` | `production` uses real email and storage, no dashboards | `development` |
| `PORT`        | the port to listen on                                   | `8080`        |
| `BASE_URL`    | the host shown in the log at start                      | `localhost`   |
| `GIN_MODE`    | `debug`, `release` or `test`                            | `debug`       |

## Database

| Variable               | Sets                            |
| ---------------------- | ------------------------------- |
| `DATABASE_CONN_STRING` | where the database is, as below |

For a project named `acme`, `.env` starts with one of these:

```sh
# SQLite
DATABASE_CONN_STRING=acme_dev.db
# Postgres
DATABASE_CONN_STRING=user=postgres password=postgres dbname=acme host=localhost port=5432 sslmode=disable
# MySQL
DATABASE_CONN_STRING=mysql:mysql@tcp(localhost:3306)/acme?parseTime=true
# MariaDB
DATABASE_CONN_STRING=mariadb:mariadb@tcp(localhost:3306)/acme?parseTime=true
```

Keep `parseTime=true` for MySQL and MariaDB, or Go cannot read their dates.

## Key-value store

| Variable                            | Sets                  | In `.env`        |
| ----------------------------------- | --------------------- | ---------------- |
| `REDIS_ADDR`, `VALKEY_ADDR`         | the host and port     | `localhost:6379` |
| `REDIS_PASSWORD`, `VALKEY_PASSWORD` | the password          | empty            |
| `REDIS_DB`, `VALKEY_DB`             | the database's number | `0`              |

## Jobs

| Variable          | Sets             | Default   |
| ----------------- | ---------------- | --------- |
| `JOBS_QUEUE_NAME` | the queue to use | `default` |

Run `make db.up` after you change it, to create the new queue.

## Email

The app sends email only in production.

| Variable        | Sets                      |
| --------------- | ------------------------- |
| `SMTP_HOST`     | the mail server           |
| `SMTP_PORT`     | its port, often 587       |
| `SMTP_USERNAME` | the user name             |
| `SMTP_PASSWORD` | the password              |
| `SMTP_FROM`     | the address email is from |

In development the app uses only `SMTP_FROM`.

## Storage

The app uses these only in production.

| Variable          | Sets                                 |
| ----------------- | ------------------------------------ |
| `S3_ACCESS_KEY`   | the access key                       |
| `S3_SECRET_KEY`   | the secret key                       |
| `S3_REGION`       | the region                           |
| `S3_BUCKET`       | the bucket                           |
| `S3_ENDPOINT_URL` | the service's address; empty for AWS |

## Add your own

Add a field to `Vars` in `cmd/app/env/env.go` and read it in `Load`:

```go
type Vars struct {
	SiteName string
	// ...
}

func Load() *Vars {
	vars := &Vars{
		SiteName: internalenv.GetEnvWithDefault("SITE_NAME", "Acme"),
		// ...
	}

	return vars
}
```

`main.go` has the result as `vars`. Add the variable to `.env.example` so others
know it is there.
