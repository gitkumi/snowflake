---
title: Dev dashboards
nav: Dashboards
description: Look at your database, email and files in the browser while you develop.
---

```sh
snowflake run acme -d sqlite3 --smtp --storage \
  --dev-db-dashboard --dev-mailbox-dashboard --dev-storage-dashboard
```

| Dashboard | Address        | Lets you                             |
| --------- | -------------- | ------------------------------------ |
| Database  | `/dev/db`      | browse tables, edit rows and run SQL |
| Mailbox   | `/dev/mailbox` | read, send and clear captured email  |
| Storage   | `/dev/storage` | view, upload and delete files        |

Each one needs its part: a [database](database.md), [email](email.md) or
[storage](storage.md). Any of them turns on [HTML](html.md).

The pages load Alpine.js from a CDN, so they need the internet.

## When they run

- The database dashboard runs only with `ENVIRONMENT=development`.
- The mailbox and storage dashboards run unless `ENVIRONMENT=production`.

> [!CAUTION] Set ENVIRONMENT on every server
> The dashboards have no login, and the database one runs any SQL. An app with
> no `ENVIRONMENT` set counts as development. The [Dockerfile](deploy.md) sets
> it to `production` for you.
