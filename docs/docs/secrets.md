---
title: Secrets
description: Read secrets from Google Secret Manager, and from a local file while you develop.
---

```sh
snowflake run acme --cloud gcp
```

With [Google Cloud](gcp.md), the app can read secrets from
[Google Secret Manager](https://cloud.google.com/security/products/secret-manager).
Without a cloud, the project has no `internal/secrets`. Pass the app its secrets
as [settings](env.md#add-your-own) instead.

Code that reads secrets uses the `SecretManager` interface in
`internal/secrets`:

```go
key, err := secretManager.Get(ctx, "stripe-key")
if errors.Is(err, secrets.ErrNotFound) {
	// no secret has that name
}
```

The server holds it as `s.secrets`. Pass it to the handlers that need it.

`Get` returns the newest value and keeps no copy. In production, each call goes
to the service, which takes time and may cost money. If you need a secret
often, read it once and keep it.

## In development

The app reads `tmp/snowflake_dev_secrets.json`. Create it and add your secrets:

```json
{ "stripe-key": "sk_test_123" }
```

Git ignores `tmp/`. You need not restart the app after you change the file.

## In production

Unless `ENVIRONMENT` is `development` or `test`, the app uses Google Secret
Manager. Name each secret in `infra/terraform.tfvars`, and `make infra.apply` makes
it and lets the app read it. See [Add a secret](gcp.md#add-a-secret).

You need not do this for the app's own [settings](env.md). `infra/` keeps the
database's connection string and the SMTP password in the secret manager too, and
Cloud Run passes them to the app. Storage needs no key.

> [!WARNING]
> Snowflake adds no example route for secrets. Do not add one that returns them,
> and do not log them.
