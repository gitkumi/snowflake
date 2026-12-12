---
title: Email
description: Send email over SMTP, and catch it in a file while you develop.
---

```sh
snowflake run acme --smtp --dev-mailbox-dashboard
```

Code that sends email uses the `Mailer` interface in `internal/smtp`:

```go
err := mailer.Send(ctx, smtp.Email{
	To:      "ada@example.com",
	Subject: "Welcome",
	Body:    "Hello, Ada.",
	HTML:    "<p>Hello, <b>Ada</b>.</p>",
})
```

`Body` is plain text. `HTML` is the same message as a web page; leave it out to
send text alone. The server holds the mailer as `s.mailer`.

## In development

Nothing leaves your machine. The app saves each email to
`tmp/snowflake_dev_mailbox.json` and keeps the last 1,000. With the
[mailbox dashboard](dashboards.md), read and search them at `/dev/mailbox`.

## In production

Unless `ENVIRONMENT` is `development` or `test`, the app sends email through the
server you name. It does not start without a host, a port and a sender:

```sh
SMTP_HOST=smtp.example.com
SMTP_PORT=587
SMTP_USERNAME=acme
SMTP_PASSWORD=secret
SMTP_FROM=hello@example.com
```

Leave `SMTP_USERNAME` empty if the server takes no login.

On Google Cloud, put these in [`infra/terraform.tfvars`](gcp.md#before-you-start)
instead.

If the server is out of reach or busy, the app tries up to three times. It gives
up after ten seconds in all, so a dead server can hold a request that long. Send
from a [job](jobs.md) if that matters. It does not try again when the server
refuses the email.

## The example route

`POST /api/send` takes a form with `to`, `subject`, `body` and, if you like,
`html`:

```sh
curl localhost:8080/api/send -d to=ada@example.com -d subject=Hi -d body=Hello
```

> [!WARNING]
> Anyone who can reach this route can send email as you. Remove it or put it
> behind a login [before you go live](go-live.md).
