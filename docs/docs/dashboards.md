---
title: Dev dashboards
nav: Dashboards
description: Look at your database, email, files and jobs in the browser while you develop.
---

```sh
snowflake run acme -d postgres --jobs absurd --smtp --storage \
  --dev-db-dashboard --dev-mailbox-dashboard \
  --dev-storage-dashboard --dev-jobs-dashboard
```

| Dashboard | Address        | Lets you                                    |
| --------- | -------------- | ------------------------------------------- |
| Database  | `/dev/db`      | browse tables, edit rows and run SQL        |
| Mailbox   | `/dev/mailbox` | read, search, send and clear captured email |
| Storage   | `/dev/storage` | view, upload, download and delete files     |
| Jobs      | `/dev/jobs`    | see each job's runs, retry it or cancel it  |

Each one needs its part: a [database](database.md), [email](email.md),
[storage](storage.md) or [jobs](jobs.md). Any of them turns on
[HTML](html.md).

The pages load nothing from other sites, so they work offline.

When you save a row, the database dashboard writes only the columns you changed.
Tick the NULL box to empty a column; leave the box clear to store empty text.

## When they run

They run only with `ENVIRONMENT` set to `development` or `test`. An app with no
`ENVIRONMENT` counts as development.

The dashboards have no login, and the database one runs any SQL. So in
development:

- the app listens on this machine only
- the dashboards answer only at `localhost`
- they refuse requests that other websites send through your browser

To reach the app from your phone or from a container, set `LISTEN_HOST=0.0.0.0`
in `.env`. The dashboards still answer only at `localhost`.

> [!CAUTION] Set ENVIRONMENT on every server
> Set it to `production`, or to another name such as `staging`. The
> image sets it to `production` for you. See
> [Before you go live](go-live.md#set-the-environment).
