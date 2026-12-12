---
title: SQLite in a cloud
description: Run SQLite on Google Cloud with no database server, and what that costs you.
---

```sh
snowflake run acme --cloud gcp -d sqlite3
```

You pay for no database server. The catch is that [Google Cloud](gcp.md) gives the
app no disk that lasts. So the database lives in a bucket, and
[Litestream](https://litestream.io) keeps it up to date.

On your machine nothing changes: `make dev` still uses the file `acme_dev.db`.

## Is it for you?

Choose it for a small app, and know what it costs you:

- **One copy of the app runs.** You cannot add more.
- **Each release stops the app** for a few seconds.
- **A crash can lose the last second** of changes. The app then stays down for a
  minute, until the dead copy's lock runs out. A normal stop loses nothing.
- **The database must be small**, say under 100 MB. Each start fetches all of it
  and sends all of it back. It also sits in memory; raise `memory` in
  `infra/terraform.tfvars` as it grows.

You pay for the app from the first request until up to 15 minutes after the last,
since Litestream needs the processor in between.

## How it works

Next to what [every project on Google Cloud](gcp.md#what-it-changes) gets, this
one has `cmd/start`, `internal/lock`, `litestream.yml` and a `Dockerfile`. When
the app starts in the cloud:

1. The image runs `./start`, from `cmd/start`, and not the app itself.
2. It takes a lock, so that only one copy of the app has the database.
3. It fetches the database from the bucket.
4. It runs the migrations and the app. Litestream sends each change to the bucket,
   about a second after it is made.

> [!CAUTION] Do not write to the bucket yourself
> The lock guards against other copies of the app, not against you. Never run
> `litestream replicate` on this bucket while the app runs.

## Deploy

Follow [Google Cloud](gcp.md). Two things differ:

- `make deploy` tries the migrations on a copy of the database first, and stops if
  one fails. The new version then asks the old one to stop, and runs them for real
  when it starts.
- To go back to an older version, check out its code and run `make deploy`. Do not
  send traffic back to an old revision: it would wait for the new one to let go of
  the database.

## Fetch the database

Litestream keeps seven days of history. Install it on your machine to fetch the
database as it is now, or as it was:

```sh
litestream restore -o copy.db gs://acme-123-acme-production-database/app.db
litestream restore -o old.db -timestamp 2026-01-31T12:00:00Z \
  gs://acme-123-acme-production-database/app.db
```
