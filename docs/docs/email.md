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
})
```

The body is plain text. The server holds the mailer as `s.mailer`.

## In development

Nothing leaves your machine. The app saves each email to
`tmp/snowflake_dev_mailbox.json` and keeps the last 1,000. With the
[mailbox dashboard](dashboards.md), read them at `/dev/mailbox`.

## In production

With `ENVIRONMENT=production`, the app sends email through the server you name:

```sh
SMTP_HOST=smtp.example.com
SMTP_PORT=587
SMTP_USERNAME=acme
SMTP_PASSWORD=secret
SMTP_FROM=hello@example.com
```

If a send fails, it tries up to five times. It waits one second after the
first try and doubles the wait each time, so a dead server can hold a request
for 15 seconds or more. Send from a [job](jobs.md) if that matters.

## The example route

`POST /api/send` takes a form with `to`, `subject` and `body`:

```sh
curl localhost:8080/api/send -d to=ada@example.com -d subject=Hi -d body=Hello
```

> [!WARNING]
> Anyone who can reach this route can send email as you. Remove it or put it
> behind a login before you go live.
