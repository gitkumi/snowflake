---
title: HTML
description: Write pages in templ, serve static files and add a route.
---

```sh
snowflake run acme --templ
```

Pages are [templ](https://templ.guide) components, which compile to Go.

```text
internal/html/
  pages/   one file per page
  ui/      components that pages share
  static/  files served at /static
```

The home page is `internal/html/pages/index.templ`.

## Add a page

Write the page in `internal/html/pages/about.templ`:

```templ
package pages

templ About(name string) {
	<!DOCTYPE html>
	<html lang="en">
		<head>
			<title>About { name }</title>
			<link rel="stylesheet" href="/static/reset.css"/>
		</head>
		<body>
			<h1>About { name }</h1>
		</body>
	</html>
}
```

Write its handler in `cmd/app/handlers/about_handler.go`:

```go
package handlers

import (
	"net/http"

	"acme/internal/html/pages"

	"github.com/gin-gonic/gin"
)

func HandleAbout() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		if err := pages.About("acme").Render(c.Request.Context(), c.Writer); err != nil {
			c.String(http.StatusInternalServerError, "failed to render page")
		}
	}
}
```

Add the route in `cmd/app/router.go`:

```go
router.GET("/about", handlers.HandleAbout())
```

## Build

`make build` and `make dev` run `templ generate` first. Run `make templ` to do
it alone.

Git ignores the `_templ.go` files that templ writes. After a fresh clone, run
`make templ` before any Go command, or the build will not find the pages.

## Static files

The app embeds everything in `internal/html/static`, so the program needs no
files beside it. `static/logo.svg` is served at `/static/logo.svg`.
