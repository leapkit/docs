---
index: 4
title: "Assets"
---

LeapKit's `assets` package manages static web assets (CSS, JavaScript, images, fonts, and import maps) with:

- **Content-hash fingerprinting** for cache busting (automatically recalculated on changes when `GO_ENV=development` and cached in memory otherwise).
- **Concurrency-safe access** (`sync.RWMutex`) across concurrent HTTP requests and parallel tests.
- **Production static handler** (`Manager.Handler`) with pooled gzip compression (`Content-Encoding: gzip`, `Vary: Accept-Encoding`, stripped `Content-Length`) for text/web formats and `Cache-Control: public, max-age=31536000, immutable` when `GO_ENV=production`.
- **Import map rendering** (`Manager.ImportMap`) with automatic fingerprinting of both `imports` and `scopes`.
- **Source protection**: `.go` files in embedded directories are automatically blocked from being served.

## Quick Setup with `server.WithAssets`

Pass your `embed.FS` and URL serving path to `server.WithAssets`:

```go
// internal/system/assets/assets.go
package assets

import "embed"

//go:embed *
var Files embed.FS
```

```go
r := server.New(
	server.WithAssets(assets.Files, "/public"),
)
```

`server.WithAssets` automatically:

1. Mounts `manager.Handler()` at `/public/` (with gzip compression and immutable production caching).
2. Attaches the asset `Manager` to the request context (for `assets.Path`, `assets.PathFor`, and `assets.ImportMap`) and exposes `assetManager`, `assetPath`, and `importMap` in the request valuer.

## Using Helpers in Views

With Gomponents (or any Go handler), read fingerprinted paths and import maps directly from `r.Context()`:

```go
h.Link(h.Rel("stylesheet"), h.Href(assets.Path(r.Context(), "application.css")))
```

Or render the import map with `assets.ImportMap(r.Context())`, which outputs:

```html
<link rel="stylesheet" href="/public/application-e1faffb3e614e6c2fba74296962386b7.css">
<script type="importmap">
{
  "imports": {
    "application": "/public/application-4b227777d4dd1fc61c6f884f48641d02.js"
  }
}
</script>
<script type="module">import "application";</script>
```

> If `importmap.json` defines an `"application"` entry, `ImportMap()` automatically appends `<script type="module">import "application";</script>`.

## Standalone `assets.Manager`

If you render HTML with another library (such as `gomponents` or `templ`) or want to customize handler options, create a manager directly:

```go
package assets

import (
	"embed"
	"net/http"

	"go.leapkit.dev/core/assets"
)

//go:embed *
var files embed.FS

var Manager = assets.NewManager(files, "/public")

// PathFor returns the fingerprinted URL (falls back to name on error).
func PathFor(name string) string {
	return Manager.Path(name)
}

// Handler returns the production-ready static asset handler.
func Handler() http.Handler {
	return Manager.Handler()
}
```

Mount it directly on your router — `Manager.Handler()` strips the serving path prefix automatically:

```go
r.Handle("GET /public/{path...}", assets.Handler())
```

### Handler Options

Customize `Manager.Handler(...)` with functional options:

- `assets.WithGzip(enabled bool)` — enable or disable gzip compression for compressible formats (`.js`, `.mjs`, `.cjs`, `.css`, `.html`, `.svg`, `.json`, `.map`, `.xml`, `.txt`, `.wasm`, `.ttf`, `.otf`, `.eot`). Enabled by default; `HEAD`, `Range`, binary formats, and error responses are never gzipped.
- `assets.WithCacheControl(value string)` — override the `Cache-Control` header on `2xx`/`304` responses (pass `""` to disable even in production). Defaults to `"public, max-age=31536000, immutable"` when `GO_ENV=production`.

```go
handler := assets.Manager.Handler(
	assets.WithGzip(true),
	assets.WithCacheControl("public, max-age=86400"),
)
```
