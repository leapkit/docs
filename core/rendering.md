---
title: Rendering
index: 7
---

LeapKit's `render` package provides lightweight, template-engine-agnostic HTTP rendering primitives (`render.Node`, `render.NodeFunc`, `render.HTML`, `render.OK`) along with `render.TemplateFS` for file-based templates.

It works out of the box with [Gomponents](https://www.gomponents.com/) (used in `leapkit/template`), `html/template`, `templ`, or any other rendering library.

## Rendering with Gomponents

Any `gomponents.Node` implements `render.Node` directly (`Render(io.Writer) error`), so you can pass components straight to `render.OK` or `render.HTML`.

Define a shared layout in `internal/system/layout_el.go` (using the `*_el.go` suffix for HTML-generating view files):

```go
package system

import (
	"net/http"

	g "maragu.dev/gomponents"
	c "maragu.dev/gomponents/components"
	h "maragu.dev/gomponents/html"

	"go.leapkit.dev/core/assets"
)

func Layout(r *http.Request, children ...g.Node) g.Node {
	return c.HTML5(c.HTML5Props{
		Title:    "LeapKit",
		Language: "en",
		Head: []g.Node{
			h.Link(h.Rel("stylesheet"), h.Href(assets.Path(r.Context(), "application.css"))),
			h.Script(h.Src("https://unpkg.com/htmx.org@2.0.0")),
		},
		Body: []g.Node{
			h.Main(g.Group(children)),
		},
	})
}
```

Keep your HTML elements in `internal/home/index_el.go` and render them from `internal/home/index.go` with `render.OK(w, node)` (HTTP 200) or `render.HTML(w, status, node)`:

```go
// internal/home/index_el.go
package home

import (
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func indexPage() g.Node {
	return h.H1(g.Text("Welcome to LeapKit"))
}
```

```go
// internal/home/index.go
package home

import (
	"net/http"

	"go.leapkit.dev/core/render"
	"go.leapkit.dev/core/server"
	"go.leapkit.dev/template/internal/system"
)

func Index(w http.ResponseWriter, r *http.Request) {
	if err := render.OK(w, system.Layout(r, indexPage())); err != nil {
		server.Errorf(w, http.StatusInternalServerError, "rendering page: %v", err)
	}
}
```

For HTMX partial responses, pass a fragment node directly to `render.OK(w, fragment)` without wrapping it in `system.Layout`.

### Buffered Writes

`render.HTML` buffers the rendered output before writing headers or status codes to `w`. If rendering returns an error, no partial HTML or `Content-Type` header is sent to the client.

## Using File-Based Templates (`html/template`, etc.)

If you prefer file-based templates, combine `render.TemplateFS` with `render.NodeFunc`:

```go
//go:embed **/*.html
var tmpls embed.FS

var templateFS = render.TemplateFS(tmpls, "internal")

func Index(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFS(templateFS, "home/index.html")
	if err != nil {
		server.Errorf(w, http.StatusInternalServerError, "parsing template: %v", err)
		return
	}

	err = render.OK(w, render.NodeFunc(func(out io.Writer) error {
		return tmpl.Execute(out, server.Valuer(r.Context()).Values())
	}))
	if err != nil {
		server.Errorf(w, http.StatusInternalServerError, "rendering page: %v", err)
	}
}
```

### Live Reloading with `render.TemplateFS`

`render.TemplateFS(embeddedFS, dir)` automatically switches behavior based on `GO_ENV`:

- When `GO_ENV` is `"development"` (or unset), templates are read directly from `dir` on disk so edits appear immediately on refresh without rebuilding.
- In `"production"` (or any other environment), templates are served from `embeddedFS` inside the compiled binary.
