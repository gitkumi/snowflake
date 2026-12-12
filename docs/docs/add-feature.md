---
title: Add a feature
description: Add comments to the example posts, from the table to the route.
---

Every project with a database starts with a small [API for posts](layout.md#the-example).
This page adds comments to it. You add most features in the same four steps: a
table, its queries, the handlers and the routes.

The SQL here is for SQLite. Postgres, MySQL and MariaDB name some column types in
another way, and MySQL and MariaDB have no `RETURNING`. There, follow the files for
posts, which are written for your database.

## Create the table

Put this in `cmd/app/sql/migrations/20261214080000_comments.sql`:

```sql
-- +goose Up
CREATE TABLE comments (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  post_id INTEGER NOT NULL REFERENCES posts (id) ON DELETE CASCADE,
  body TEXT NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
DROP TABLE comments;
```

Run it:

```sh
make db.up
```

## Write the queries

Put these in `cmd/app/sql/queries/comments.sql`:

```sql
-- name: ListComments :many
SELECT * FROM comments
WHERE post_id = sqlc.arg(post_id)
ORDER BY id;

-- name: CreateComment :one
INSERT INTO comments (post_id, body)
SELECT posts.id, sqlc.arg(body) FROM posts
WHERE posts.id = sqlc.arg(post_id)
RETURNING *;
```

`CreateComment` takes the post's id from `posts`, so it adds nothing if there is no
such post. `sqlc.arg` names a value that the Go code passes in.

Turn them into Go:

```sh
make sqlc
```

This writes a function for each query in `cmd/app/repo`.

## Write the handlers

Put these in `cmd/app/handlers/comment_handler.go`:

```go
package handlers

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"acme/cmd/app/repo"

	"github.com/gin-gonic/gin"
)

// HandleListComments lists a post's comments, oldest first.
func HandleListComments(queries *repo.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		postID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "the post's id must be a number"})
			return
		}

		comments, err := queries.ListComments(c.Request.Context(), postID)
		if err != nil {
			slog.ErrorContext(c.Request.Context(), "failed to list comments", "error", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list comments"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"data": comments})
	}
}

// HandleCreateComment adds a comment to a post and returns it.
func HandleCreateComment(queries *repo.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		postID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "the post's id must be a number"})
			return
		}

		var input struct {
			Body string `json:"body" binding:"required,max=10000"`
		}
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		comment, err := queries.CreateComment(c.Request.Context(), repo.CreateCommentParams{
			PostID: postID,
			Body:   input.Body,
		})
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "no such post"})
			return
		}
		if err != nil {
			slog.ErrorContext(c.Request.Context(), "failed to create comment", "error", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create comment"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"data": comment})
	}
}
```

If your module is not `acme`, change it in the import.

A handler takes what it needs, here the queries, and returns a `gin.HandlerFunc`.

## Add the routes

In `cmd/app/router.go`, put these below the routes for posts:

```go
		api.GET("/posts/:id/comments", handlers.HandleListComments(queries))
		api.POST("/posts/:id/comments", handlers.HandleCreateComment(queries))
```

## Try it

Run `make dev`. In another terminal, create a post and comment on it:

```sh
curl localhost:8080/api/posts -d '{"title":"Hello"}'
curl localhost:8080/api/posts/1/comments -d '{"body":"Nice post."}'
```

```json
{
  "data": {
    "id": 1,
    "post_id": 1,
    "body": "Nice post.",
    "created_at": "2026-12-14T08:00:00Z"
  }
}
```

If your first post has another id, use that. Then list the comments:

```sh
curl localhost:8080/api/posts/1/comments
```

Before you commit, run `make ci`. It checks the code, runs the tests and builds the
app.

## Next

- [Database](database.md) has more on migrations and queries.
- [HTML](html.md) shows how to add a page.
- [Before you go live](go-live.md) shows how to remove the example, and what else to
  close.
