---
title: Storage
description: Store files in Google Cloud Storage, S3 or a service like it, and in a local file while you develop.
---

```sh
snowflake run acme --storage --dev-storage-dashboard
```

| `--cloud`     | Service                                                                                |
| ------------- | -------------------------------------------------------------------------------------- |
| `gcp`         | [Google Cloud Storage](https://cloud.google.com/storage), through Google's own package |
| `none`        | [S3](https://aws.amazon.com/s3/), or a service with the same API, such as MinIO or R2  |

The cloud decides the service, and you get the code for that one only. Your own
code is the same for both, since it uses the `Storage` interface in
`internal/storage`:

```go
type Storage interface {
	Get(ctx context.Context, key string) (*Object, error)
	List(ctx context.Context, prefix string) ([]ObjectInfo, error)
	Upload(ctx context.Context, key string, body io.Reader) error
	Delete(ctx context.Context, key string) error
	DownloadURL(ctx context.Context, key string, expires time.Duration) (string, error)
	UploadURL(ctx context.Context, key string, expires time.Duration) (string, error)
}
```

The server holds the store as `s.storage`.

`Get` opens the file. Read `Body`, then close it:

```go
object, err := store.Get(ctx, "photo.jpg")
if errors.Is(err, storage.ErrNotFound) {
	// There is no such file.
}
if err != nil {
	return err
}
defer object.Body.Close()
```

`Upload` reads from any `io.Reader`. It works out the content type from the key's
extension or, failing that, from the content.

## Let the browser fetch files

`DownloadURL` and `UploadURL` return an address that works until it expires. The
browser then talks to the bucket, and the file does not pass through your app:

```go
url, err := store.DownloadURL(ctx, "photo.jpg", 15*time.Minute)
```

To upload, send the file to the address with `PUT`. The bucket must allow your
site in its CORS rules; on Google Cloud, `infra/gcs.tf` shows how.

Anyone who has the address can use it, so check who is asking before you hand
one out.

## In development

The app keeps files in `tmp/snowflake_dev_storage`. With the
[storage dashboard](dashboards.md), see them at `/dev/storage`. The addresses
above point back at the app, and do not expire.

## In production

Unless `ENVIRONMENT` is `development` or `test`, the app uses your bucket.

### Google Cloud Storage

```sh
GCS_BUCKET=acme
```

The app does not start without it. [`make infra.apply`](gcp.md) makes the bucket
and sets this.

There are no keys. The app uses
[Application Default Credentials](https://cloud.google.com/docs/authentication/application-default-credentials),
which on Cloud Run are the app's own account. Elsewhere, give the account
`roles/storage.objectUser` on the bucket and, for `DownloadURL` and `UploadURL`,
`roles/iam.serviceAccountTokenCreator` on itself. An address works for seven days
at most.

### S3

The app does not start without these, except the last:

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
> it. Remove them or put them behind a login
> [before you go live](go-live.md).
