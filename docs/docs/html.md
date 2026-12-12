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

The home page is `internal/html/pages/index.templ`. `Layout`, in
`layout.templ`, is the frame that every page shares.

## Add a page

Write the page in `internal/html/pages/about.templ`:

```templ
package pages

templ About(name string) {
	@Layout("About " + name) {
		<h1>About { name }</h1>
	}
}
```

Write its handler in `cmd/app/handlers/about_handler.go`:

```go
package handlers

import (
	"net/http"

	"acme/internal/html"
	"acme/internal/html/pages"

	"github.com/gin-gonic/gin"
)

func HandleAbout() gin.HandlerFunc {
	return func(c *gin.Context) {
		html.Render(c, http.StatusOK, pages.About("acme"))
	}
}
```

`html.Render` writes nothing until the whole page is ready, so an error gives a
clean 500.

Add the route in `cmd/app/router.go`:

```go
router.GET("/about", handlers.HandleAbout())
```

## Build

Every `make` command that compiles the app runs `templ generate` first. Run
`make templ` to do it alone.

Git ignores the `_templ.go` files that templ writes. After a fresh clone, run
`make setup` or `make templ` before you call `go` yourself, or the build will
not find the pages.

## Static files

The app embeds everything in `internal/html/static`, so the program needs no
files beside it. `static/logo.svg` is served at `/static/logo.svg`.

Browsers keep a copy of each file and download it again only after it changes.
