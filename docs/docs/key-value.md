---
title: Key-value store
description: Add Redis or Valkey, and use the client in your handlers.
---

```sh
snowflake run acme --kvs valkey
```

| Choice   | Server in `devenv.yaml` | Client                                              |
| -------- | ----------------------- | --------------------------------------------------- |
| `redis`  | Redis 7                 | [go-redis](https://github.com/redis/go-redis)       |
| `valkey` | Valkey 8                | [valkey-go](https://github.com/valkey-io/valkey-go) |

Start the server with `make devenv.up`. It listens on port 6379.

The app opens one client and keeps it on the server as `s.redis` or
`s.valkey`. Pass it to the handlers that need it, as `router.go` does for the
[health check](layout.md#health).

Snowflake adds no cache or session code. It gives you the client.

## Settings

Redis reads `REDIS_ADDR`, `REDIS_PASSWORD` and `REDIS_DB`. Valkey reads
`VALKEY_ADDR`, `VALKEY_PASSWORD` and `VALKEY_DB`. See [Settings](env.md).
