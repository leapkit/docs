---
title: Rendering
index: 7
---

LeapKit's `render` package renders HTML templates using the [Plush](https://github.com/gobuffalo/plush) templating engine, with support for layouts, partials, custom helpers, and automatic live reloading from disk during development.

## Setup

Register `render.Middleware` on your router so every request receives a render page in its context:

```go
package internal

import (
	"embed"

	"go.leapkit.dev/core/render"
	"go.leapkit.dev/core/server"
)

//go:embed **/*.html
var tmpls embed.FS

func New() App {
	r := server.New()

	r.Use(render.Middleware(
		render.TemplateFS(tmpls, "internal"),
		render.WithDefaultLayout("system/layout.html"),
		render.WithHelpers(map[string]any{
			"appName": func() string { return "My App" },
		}),
	))

	// ...
}
```

### Live Reloading with `render.TemplateFS`

`render.TemplateFS(embeddedFS, dir)` automatically switches behavior based on `GO_ENV`:

- When `GO_ENV` is `"development"` (or unset), templates are read directly from `dir` on disk so edits appear immediately on refresh without rebuilding.
- In `"production"` (or any other environment), templates are served from `embeddedFS` inside the compiled binary.

### Options

- **`render.WithDefaultLayout(path)`**: Sets the base layout template used by `rw.Render(...)`.
- **`render.WithHelpers(map[string]any)`**: Registers global helper functions or values available to all templates.

> **Note:** `render.InCtx` is an alias for `render.Middleware`.

## Rendering Templates in Handlers

Retrieve the page renderer from the request context with `render.FromCtx(r.Context())`, attach template variables with `rw.Set(key, value)`, and render:

```go
func Index(w http.ResponseWriter, r *http.Request) {
	rw := render.FromCtx(r.Context())
	rw.Set("users", []string{"Alice", "Bob"})

	if err := rw.Render("users/index.html"); err != nil {
		server.Errorf(w, http.StatusInternalServerError, "rendering page: %v", err)
	}
}
```

### Render Methods

Assuming a default layout (`system/layout.html`) that outputs `<%= yield %>`:

- **`rw.Render("users/index.html")`** — renders the template wrapped in the default layout.
- **`rw.RenderWithLayout("users/index.html", "system/minimal.html")`** — renders the template wrapped in a specific layout.
- **`rw.RenderClean("users/row.html")`** — renders the template with **no layout** (ideal for HTMX partial responses).

### Example Templates

```html
<!-- internal/system/layout.html -->
<!DOCTYPE html>
<html>
<head>
	<link rel="stylesheet" href="<%= assetPath(`application.css`) %>">
	<%= importMap() %>
</head>
<body>
	<%= yield %>
</body>
</html>
```

```html
<!-- internal/users/index.html -->
<ul>
	<%= for (user) in users { %>
		<li><%= user %></li>
	<% } %>
</ul>
```

Values set in LeapKit's request valuer (such as `request`, `currentURL`, `assetPath`, `importMap`, `flash`, and `session`) are automatically available inside your Plush templates.
