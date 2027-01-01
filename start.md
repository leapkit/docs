---
title: Getting Started
index: 2
---

The only requirement to start using LeapKit is **Go 1.27 or higher**. You can download the latest release from [go.dev/dl](https://go.dev/dl/).

## Create a New Project

Generate a new LeapKit application using the official scaffolder:

```sh
go run go.leapkit.dev/new@latest myapp
cd myapp
```

This creates a ready-to-run Go web application in `./myapp`, downloads Go dependencies, and runs initial database migrations. You can also pass a full Go module path (e.g. `github.com/acme/myapp`), omit arguments for interactive prompts, or pass `-skip-setup` to skip the automatic setup steps.

## Project Structure

A freshly generated LeapKit project looks like this:

```text
├── bin/
├── cmd/
│   ├── app/
│   │   └── main.go            # App entrypoint (JSON slog, env.Load, graceful ListenAndServe)
│   └── migrate/
│       └── migrate.go         # Standalone migration runner for deploys
├── internal/
│   ├── home/
│   │   ├── index.go           # HTTP handler
│   │   └── index_el.go        # Gomponents view elements
│   ├── system/
│   │   ├── assets/
│   │   │   ├── application.css
│   │   │   └── application.js
│   │   ├── migrations/
│   │   │   └── 00000000000000_create_schema_migrations.sql
│   │   ├── assets.go          # Embedded static assets
│   │   ├── layout_el.go       # Default HTML layout (Gomponents)
│   │   └── migrations.go      # Embedded SQL migrations
│   ├── app.go                 # Server, middleware, and route wiring
│   └── app_test.go            # Starter HTTP handler & asset test
├── .dockerignore
├── .env                       # Local development environment variables
├── .gitignore
├── Dockerfile                 # Multi-stage Debian Trixie production build
├── go.mod
├── go.sum
├── Procfile                   # Processes managed by `go tool dev`
└── README.md
```

## Run Locally

Start the development server (with live reload via `Procfile`):

```sh
go tool dev
```

Your app is now running at [http://localhost:3000](http://localhost:3000).

## How Entrypoints Work

`cmd/app/main.go` configures structured JSON logging (`go tool dev` pretty-prints those JSON lines in development), explicitly loads `.env` (without overwriting real environment variables), and listens with graceful shutdown on `SIGINT`/`SIGTERM`:

```go
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if err := env.Load(); err != nil {
		slog.Error("loading .env file", "error", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app := internal.New()
	slog.Info("server started", "addr", app.Addr())

	if err := app.ListenAndServe(ctx); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
```

## Deploying with Docker

The template includes a multi-stage `Dockerfile` based on `golang:1.27-trixie` and `debian:trixie-slim` that builds both `app` and `migrate` binaries and runs `migrate && exec app` on startup:

```sh
docker build -t myapp .
docker run -p 3000:3000 -e GO_ENV=production myapp
```

## Next Steps

- Learn about [**Routing, Middleware & Services**](/core/routing.html)
- Configure [**Sessions & Flashes**](/core/session.html)
- Set up [**Database & Migrations**](/core/database.html)
- Explore [**LeapKit CLI Tools**](/tools/serve.html)
