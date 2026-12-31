---
index: 1
title: "Serving your app"
---

The `dev` tool (`go.leapkit.dev/tools/dev`) runs your LeapKit app in development mode with live reloading and multi-process orchestration via a `Procfile`.

## Installation

If you created your project from `go.leapkit.dev/template`, `dev` is already registered in `go.mod`. To add it to an existing Go project:

```sh
go get -tool go.leapkit.dev/tools/dev@latest
```

## Usage

Define the processes you want to run locally in a `Procfile` at the root of your project:

```yaml
# Procfile
app: go run ./cmd/app
css: go tool tailo --watch --i internal/system/assets/tailwind.css -o internal/system/assets/application.css
```

Start all processes with:

```sh
go tool dev
```

```text
2026-01-02 03:04:05 app | INFO  server started addr=0.0.0.0:3000
2026-01-02 03:04:05 app | INFO  GET / 200 1.42ms
2026-01-02 03:04:05 css | watching internal/system/assets/tailwind.css
```

## Structured JSON Log Formatting

`go tool dev` automatically detects `log/slog` JSON lines emitted by your app and formats them for readable terminal output:

- Colored log levels (`DEBUG`, `INFO`, `WARN`, `ERROR`)
- Compact HTTP request lines (`GET /users 200 1.42ms`) with status-code coloring
- Sorted `key=value` attributes without repeating the timestamp prefix

Plain text output, compiler errors, stack traces, and non-`slog` JSON lines pass through unchanged. This lets your app emit consistent JSON logs in both development and production without environment-specific logger branches.

## Live Reloading

`go tool dev` watches for changes in `.go` files and automatically rebuilds and restarts your processes. Use `--watch.extensions` to watch additional file extensions:

```sh
go tool dev --watch.extensions=.go,.html,.css,.js
```
