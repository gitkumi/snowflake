---
title: Google Cloud
description: What --cloud gcp changes in a project, and how to deploy it to Cloud Run.
---

`--cloud gcp` gives a project what it needs to run on Google Cloud:

```sh
snowflake run acme --cloud gcp -d postgres --storage
```

The flag only writes files. You need no account to use it, and nothing exists on
Google Cloud, or costs money, until you [set it up](#before-you-start).

## What it changes

Every project with the flag gets these:

| New                               | What it does                                                     |
| --------------------------------- | ---------------------------------------------------------------- |
| `infra/`                          | describes the servers, for [OpenTofu](https://opentofu.org)      |
| `scripts/deploy.sh`               | builds and releases the app; `make deploy` runs it               |
| `internal/secrets/`               | reads [secrets](secrets.md); the server holds it as `s.secrets`  |
| `make deploy`, `make cloud.check` | [release the app](make.md#cloud)                                 |
| `make infra.…`                    | [make, change and delete the servers](make.md#infrastructure)    |
| `GOOGLE_CLOUD_PROJECT`            | a [setting](env.md#secrets) that names your Google Cloud project |

Some parts come out another way:

| Part                          | Without a cloud                        | With `--cloud gcp`                                        |
| ----------------------------- | -------------------------------------- | --------------------------------------------------------- |
| [Storage](storage.md)         | S3: `s3.go` and the `S3_…` settings    | Cloud Storage: `gcs.go` and `GCS_BUCKET`                  |
| MariaDB                       | you can choose it                      | you cannot; Cloud SQL does not have it                    |
| [SQLite](sqlite-cloud.md)     | a file beside the app; no `Dockerfile` | a `Dockerfile`, and code that keeps the file in a bucket  |
| [Jobs](jobs.md) in production | run inside the app                     | run in a process of their own                             |
| Logs in production            | JSON                                   | JSON, with the field names that Google looks for          |
| Passwords in production       | settings that you pass to the app      | kept in Secret Manager, which Cloud Run passes to the app |

The rest is the same: your routes, pages, queries and migrations do not know about
the cloud. Nor does your work change. `make dev` and `make test` need no account,
since email, files and secrets stay in local files.

Choose the cloud when you create the project, as Snowflake cannot add it later.
To move a project you have, create another with the same flags and `--cloud gcp`,
compare the two and copy what differs.

## What runs where

Once you deploy, each part has its own service:

| Part                             | Service                                                                     |
| -------------------------------- | --------------------------------------------------------------------------- |
| the app                          | [Cloud Run](https://cloud.google.com/run)                                   |
| the [worker](jobs.md)            | a Cloud Run worker pool                                                     |
| the migrations                   | a Cloud Run job                                                             |
| [Postgres or MySQL](database.md) | [Cloud SQL](https://cloud.google.com/sql)                                   |
| [SQLite](sqlite-cloud.md)        | a Cloud Storage bucket                                                      |
| [files](storage.md)              | [Cloud Storage](https://cloud.google.com/storage)                           |
| passwords                        | [Secret Manager](https://cloud.google.com/security/products/secret-manager) |
| images                           | Artifact Registry                                                           |

You get only the services for the parts you chose.

SQLite works, but it changes how the app runs and stops. Read
[SQLite in a cloud](sqlite-cloud.md) before you choose it.

## Before you start

1. Create a [project](https://console.cloud.google.com/projectcreate) and turn on
   billing.
2. Install [gcloud](https://cloud.google.com/sdk/docs/install),
   [OpenTofu](https://opentofu.org/docs/intro/install/) and Podman or Docker,
   which builds the image. Jobs need a gcloud that knows worker pools;
   `gcloud components update` gets the newest.
3. Log in. OpenTofu uses the second login:

   ```sh
   gcloud auth login
   gcloud auth application-default login
   ```

4. Set the project's ID at the top of the `Makefile`:

   ```make
   GCP_PROJECT := acme-123
   GCP_REGION := us-central1
   ```

If you chose email, put the mail server in `infra/terraform.tfvars`. Git ignores
that file. Google Cloud blocks port 25, so use 587:

```hcl
smtp_host     = "smtp.example.com"
smtp_from     = "hello@example.com"
smtp_username = "acme"
smtp_password = "secret"
```

## Deploy

Anyone who has the address can open the app, so work through
[Before you go live](go-live.md) first.

Create the servers. The database takes about ten minutes:

```sh
make infra.init   # once
make infra.apply  # once, and each time you change infra/
```

The address shows a sample page from Google until you release the app. Do that
now, and each time you change it:

```sh
make deploy
```

It builds the image, runs the migrations and puts the image live, then prints the
address. If a migration fails, the old version stays. It deploys the files in your
folder, whether or not you have committed them. The project's GitHub workflow runs
the tests and does not deploy.

The old version runs for a moment after the migrations, so write migrations that
[it can live with](database.md#change-a-table). With SQLite, a release
[works in another way](sqlite-cloud.md#deploy).

## What it costs

Everything is the smallest size there is. The app scales to zero, so it costs
nothing while no one uses it. These cost money all the time:

- the database, a `db-f1-micro`
- the worker, if you chose jobs

With SQLite there is neither, but
[the app itself costs more](sqlite-cloud.md#is-it-for-you).

`db-f1-micro` shares its processor with others, and Google gives no uptime promise
for it. Move to a larger one before you depend on it. In `infra/terraform.tfvars`:

```hcl
database_tier      = "db-custom-1-3840"
database_max_conns = 10
max_instances      = 5
```

Each copy of the app, and the worker, opens up to `database_max_conns`
connections. The smallest Postgres server takes about 25 in all.

## Read the logs

```sh
gcloud run services logs read acme-production --region us-central1
```

Or use the Logs Explorer. The app names its fields as Google expects, so you can
filter by severity.

## Add a setting

The app on Cloud Run does not read your `.env`. `infra/` passes it the settings
that Snowflake knows. When you [add your own](env.md#add-your-own), add it to
`settings` in `infra/cloud_run.tf` too, and run `make infra.apply`:

```hcl
settings = {
  SITE_NAME = "Acme"
  # ...
}
```

If it is a password or a key, make it a secret instead.

## Add a secret

Name the [secrets](secrets.md) your code reads in `infra/terraform.tfvars` and run
`make infra.apply`:

```hcl
app_secrets = ["stripe-key"]
```

This makes the secret and lets the app read it. Then give it a value, which stays
out of the state:

```sh
printf %s "sk_live_123" | gcloud secrets versions add stripe-key --data-file=-
```

## Add an environment

```sh
make infra.apply DEPLOY_ENV=staging
make deploy DEPLOY_ENV=staging
```

Each has its own servers and its own state. With `app_secrets`, use another Google
Cloud project too, since secrets have the same name in each environment. Pass
`GCP_PROJECT=acme-staging` as well, and run `make infra.init` with it once.

## Delete it all

Empty the app's buckets first, if it has any: OpenTofu does not delete one that
holds files. Cloud SQL also refuses to go until you say so, which the first
command does. Without Postgres or MySQL, skip it:

```sh
TF_VAR_deletion_protection=false make infra.apply
make infra.destroy
```

The bucket that holds OpenTofu's state stays. Delete it yourself.
