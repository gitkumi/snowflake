---
title: Storage
description: Store files in S3 or a service like it, and in a local file while you develop.
---

```sh
snowflake run acme --storage --dev-storage-dashboard
```

Code that stores files uses the `Storage` interface in `internal/storage`:

```go
type Storage interface {
	Get(ctx context.Context, key string) (string, error)
	List(ctx context.Context, prefix string) ([]ObjectInfo, error)
	Upload(ctx context.Context, key string, file multipart.File) (string, error)
	Delete(ctx context.Context, key string) error
}
```

`Get` saves the file to a temporary folder and returns its path. Delete it when
you are done. The server holds the store as `s.storage`.

## In development

The app saves files to `tmp/snowflake_dev_storage.json` and keeps the last
1,000. With the [storage dashboard](dashboards.md), see them at `/dev/storage`.

## In production

With `ENVIRONMENT=production`, the app uses your bucket:

```sh
S3_ACCESS_KEY=key
S3_SECRET_KEY=secret
S3_REGION=us-east-1
S3_BUCKET=acme
S3_ENDPOINT_URL=
```

Leave `S3_ENDPOINT_URL` empty for AWS. Set it for a service that copies the S3
API, such as MinIO or Cloudflare R2.

## The example routes

```sh
curl localhost:8080/api/storage/upload -F file=@photo.jpg
curl 'localhost:8080/api/storage?prefix=photo'
```

The first stores the file under its own name and replaces any file that has
it. The second lists files.

> [!WARNING]
> Anyone who can reach these routes can fill your bucket and list what is in
> it. Remove them or put them behind a login before you go live.
