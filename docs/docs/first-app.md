---
title: Your first app
description: Create an app with SQLite, add a resource and call it.
---

This page builds a small API for posts. It uses SQLite, so you need no
container.

## Create it

```sh
snowflake run acme -d sqlite3
cd acme
make tools.install
```

Snowflake writes the files, fetches the packages, builds the app and makes the
first git commit.

## Add posts

```sh
snowflake gen resource Post posts title:string body:text published:bool
```

It writes four files, runs sqlc and prints the lines that connect them:

```text
Add these imports to cmd/app/router.go:
    "acme/cmd/app/repo"
    "acme/cmd/app/service"

Add this inside newRouter in cmd/app/router.go:
    queries := repo.New(s.db)
    postService := service.NewPostService(queries)
    handlers.RegisterPostRoutes(api, postService)
```

Open `cmd/app/router.go`. Add the imports, then paste the three lines at the
end of `newRouter`, above `return router`:

```go
	queries := repo.New(s.db)
	postService := service.NewPostService(queries)
	handlers.RegisterPostRoutes(api, postService)

	return router
}
```

## Run it

```sh
make db.up
make dev
```

`make db.up` creates the `posts` table. `make dev` starts the app and restarts
it when you save a file.

## Call it

```sh
curl localhost:8080/api/posts \
  -d '{"title":"Hello","body":"My first post.","published":true}'
```

```json
{
  "data": {
    "id": 1,
    "title": "Hello",
    "body": "My first post.",
    "published": true,
    "created_at": "2026-12-12T11:43:22Z",
    "updated_at": "2026-12-12T11:43:22Z"
  }
}
```

```sh
curl localhost:8080/api/posts
```

## Next

- [Generate a resource](resources.md) lists the field types and routes.
- [Project layout](layout.md) shows where things live.
- [Create a project](new.md) covers the other features.
