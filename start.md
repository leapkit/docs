---
title: Getting Started
index: 2
---

The only requirement to start using LeapKit is **Go 1.27 or higher**. You can download the latest release from [go.dev/dl](https://go.dev/dl/).

## Create a New Project

Generate a new LeapKit application using `gonew` and the official template:

```sh
go run golang.org/x/tools/cmd/gonew@latest go.leapkit.dev/template@latest myapp
cd myapp
```

This creates a ready-to-run Go web application in `./myapp`.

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
│   ├── migrations/
│   │   ├── 0_migrations.sql
│   │   ├── 20241113163842_add_pragmas.sql
│   │   └── migrations.go      # Embedded SQL migrations
│   ├── system/
│   │   ├── assets/
│   │   │   ├── application.js
│   │   │   ├── assets.go      # Embedded static assets
│   │   │   └── tailwind.css
│   │   └── layout_el.go       # Default HTML layout (Gomponents)
│   └── app.go                 # Server, middleware, and route wiring
├── .dockerignore
├── .env                       # Local development environment variables
├── .gitignore
├── Dockerfile                 # Multi-stage Debian Trixie production build
├── go.mod
├── go.sum
├── Procfile                   # Processes managed by `go tool dev`
└── README.md
```

## Install Dependencies & Run Locally

Download Go modules and the Tailwind CSS binary:

```sh
go mod download && go tool tailo download
```

Run database migrations:

```sh
go tool db migrate
```

Start the development server (with live reload and Tailwind watching via `Procfile`):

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
	}
}
```

## Deploying with Docker

The template includes a multi-stage `Dockerfile` based on `golang:1.27-trixie` and `debian:trixie-slim` that compiles Tailwind CSS, builds both `app` and `migrate` binaries, and runs `migrate && exec app` on startup:

```sh
docker build -t myapp .
docker run -p 3000:3000 -e GO_ENV=production myapp
```

## Next Steps

- Learn about [**Routing, Middleware & Services**](/core/routing.html)
- Configure [**Sessions & Flashes**](/core/session.html)
- Set up [**Database & Migrations**](/core/database.html)
- Explore [**LeapKit CLI Tools**](/tools/serve.html)
