---
index: 1
title: "Routing & Server"
---

LeapKit's `server` package builds directly on Go's standard `net/http` (Go 1.22+ enhanced `ServeMux` routing) and adds route grouping, inline middleware scoping, typed context keys, shared service wiring, safe HTTP timeouts, and graceful shutdown.

```go
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"go.leapkit.dev/core/server"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	r := server.New(
		server.WithHost("0.0.0.0"),
		server.WithPort("3000"),
	)

	r.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello from LeapKit!"))
	})

	slog.Info("server started", "addr", r.Addr())
	if err := r.ListenAndServe(ctx); err != nil {
		slog.Error("server stopped", "error", err)
	}
}
```

## Server Options

Pass functional options to `server.New(...)` to configure your server:

| Option | Default | Description |
| :--- | :--- | :--- |
| `WithHost(host)` | `"0.0.0.0"` | Bind address host |
| `WithPort(port)` | `"3000"` | Bind address port |
| `WithSession(secret, name, opts...)` | — | Enables cookie sessions ([Session](/core/session.html)) |
| `WithAssets(fsys, servingPath)` | — | Serves fingerprinted static assets with gzip & caching ([Assets](/core/assets.html)) |
| `WithServices(svcs)` | — | Attaches a shared `*server.Services` container to every request |
| `WithErrorMessage(status, msg)` | Built-in 404/500 pages | Customizes static error responses ([Errors](/core/errors.html)) |
| `WithErrorHandler(fn)` | Default logger + writer | Custom request-aware error handler ([Errors](/core/errors.html)) |
| `WithLogger(l)` | `slog.Default()` | Custom `*slog.Logger` used by request logging, panic recovery, and `server.Error` |
| `WithTimeouts(read, write, idle)` | `30s`, `30s`, `120s` | Configures `http.Server` timeouts (pass `0` to disable a specific timeout, e.g. for SSE/WebSockets) |
| `WithShutdownTimeout(d)` | `10s` | Maximum time `ListenAndServe` waits for active requests to drain on shutdown |

## Starting & Shutting Down the Server

`server.New(...)` returns a concrete `*server.Server` (so application packages like `internal.New()` can return `*server.Server` directly without defining a wrapper interface). Instead of manually constructing `&http.Server{}`, call `ListenAndServe(ctx)` on it:

- Applies safe defaults (`ReadHeaderTimeout: 10s`, `ReadTimeout: 30s`, `WriteTimeout: 30s`, `IdleTimeout: 120s`).
- Performs a graceful shutdown when `ctx` is cancelled and returns `nil` on clean shutdown.
- Need a custom `net.Listener` (for tests or systemd socket activation)? Use `r.Serve(ctx, ln)`.
- Need direct access to the underlying `*http.Server` (for example, to configure TLS)? Call `r.HTTPServer()`.

## Router Methods

### `Handle` and `HandleFunc`

Register standard `http.Handler` or `http.HandlerFunc` handlers using Go's method + path pattern syntax:

```go
r.HandleFunc("GET /{$}", home.Index)
r.HandleFunc("GET /users/{id}", users.Show)
r.Handle("POST /webhooks", webhooksHandler)
```

### `Group`

Group routes under a common path prefix and shared middleware stack:

```go
r.Group("/api", func(api server.Router) {
	api.Use(requireAPIKey)

	api.HandleFunc("GET /users/{$}", users.List)
	api.HandleFunc("POST /users/{$}", users.Create)
})
```

### `With` (Inline Middleware Scoping)

Use `With(mw...)` to attach middleware to one or more routes at the same path level without opening an empty `Group("", ...)` block. `With` returns a shallow copy of the router and never mutates the parent router's middleware stack:

```go
r.Group("/spaces/{space_id}", func(r server.Router) {
	r.Use(spaces.HasAccess)

	r.HandleFunc("GET /{$}", spaces.Show)
	r.With(spaces.OnlyAdmin).HandleFunc("DELETE /delete", spaces.Delete)

	// Reuse a scoped router for several admin-only routes
	admin := r.With(spaces.OnlyAdmin)
	admin.HandleFunc("GET /edit", spaces.Edit)
	admin.HandleFunc("PUT /update", spaces.Update)
})
```

### `Use` and `ResetMiddleware`

`Use(mw...)` appends middleware to the current router or group. `ResetMiddleware()` resets the middleware stack back to LeapKit's built-in base middlewares:

- **Valuer**: Attaches the request valuer (`request`, `currentURL`) used by templates and helpers.
- **RequestID**: Adds a unique `requestID` to the request context.
- **Logger**: Logs method, status, URL, and duration using `WithLogger` or `slog.Default()`. Configure `slog.SetDefault(...)` in `main.go` (e.g. `slog.NewJSONHandler(os.Stdout, nil)`) so request, panic, `server.Error`, and application logs all share one format.
- **Recoverer**: Catches panics and responds with `500 Internal Server Error` (including stack trace in `development`).

### `Folder`

Serve static files from any `io/fs.FS` at a URL prefix:

```go
r.Folder("/files/", staticFS)
```

For fingerprinted assets with gzip compression and production cache headers, use [`server.WithAssets`](/core/assets.html) or `assets.Manager.Handler()`.

## Typed Context Keys & Shared Service Wiring

Avoid brittle string context keys and unchecked type assertions by using `server.NewKey[T]()` and `server.Services`.

### Defining Typed Keys

Each call to `server.NewKey[T]()` produces a unique, compile-time type-safe key — even when multiple keys share the same Go type:

```go
package services

import "go.leapkit.dev/core/server"

var (
	Users       = server.NewKey[UserService]()
	Mailer      = server.NewKey[MailerService]()
	CurrentUser = server.NewKey[*User]()
)
```

Every `Key[T]` provides:

- `key.With(ctx, value)` — returns a derived `context.Context` carrying `value`.
- `key.Get(ctx)` — returns `(value T, ok bool)` safely (never panics, even if `ctx` is `nil`).
- `key.MustGet(ctx)` — returns `value T` or panics with a clear message if missing.
- `key.Middleware(value)` — returns a `server.Middleware` that attaches `value` to each request.
- `key.Bind(value)` — returns a `server.Binding` for use with `server.Services`.

### Wiring Services Once for HTTP, CLIs, Cron Jobs & Tests

Group your service bindings in a single `*server.Services` container and attach it to both your HTTP server and plain `context.Context` entrypoints:

```go
svcs := server.NewServices(
	services.Users.Bind(users.NewService(conn)),
	services.Mailer.Bind(mailer.NewService()),
)

// Attach to your HTTP server (single middleware for all services)
r := server.New(
	server.WithServices(svcs),
)
// Or attach to a specific route group: svcs.Attach(groupRouter)

// Reuse the exact same wiring in cron jobs, CLIs, workers, or tests
ctx := svcs.WithContext(context.Background())
```

Retrieve services cleanly in handlers or background jobs:

```go
func ListUsers(w http.ResponseWriter, r *http.Request) {
	users := services.Users.MustGet(r.Context())
	list, err := users.List(r.Context())
	// ...
}
```

## The Request Valuer

LeapKit attaches a `valuer` to every request context so middleware and components (like template engines) can share request-scoped values. By default it contains:

- `request`: the current `*http.Request`
- `currentURL`: `r.URL.String()`

You can read values with `server.Valuer(r.Context())`, or set values via the `Set(string, any)` interface:

```go
if vlr, ok := r.Context().Value("valuer").(interface{ Set(string, any) }); ok {
	vlr.Set("appName", "My App")
}
```
