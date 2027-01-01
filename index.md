---
title: "LeapKit 🚀🎒"
index: 1
---

Welcome to **LeapKit** — a lightweight, modular Go web toolkit built directly on top of Go's standard library (`net/http`, `database/sql`, `io/fs`).

> **Pre-1.0 (`v0.x`):** LeapKit is under active development. APIs, defaults, and behavior **will change** across `v0.x` releases—there are no stability or backwards-compatibility guarantees until `v1.0`.

LeapKit is designed for developers who want to ship real web applications in Go without fighting heavy frameworks or complex frontend build pipelines. Every package can be adopted on its own or combined into a cohesive full-stack setup.

## Why LeapKit?

- **Built on the standard library**: Uses standard `http.Handler`, `http.HandlerFunc`, Go 1.22+ routing patterns, and `database/sql`.
- **Modular by design**: Import only the packages you need — routing, sessions, forms, assets, rendering, database, or environment loading.
- **Production defaults out of the box**: Safe HTTP timeouts, graceful shutdown, gzipped & fingerprinted static assets with immutable caching, and type-safe service wiring.
- **No JS bundler required**: Manage frontend modules with native browser import maps and `go tool importmap`.
- **Single-binary deploys**: Embed templates, static assets, and SQL migrations right into your Go binary.

## Ecosystem

LeapKit is organized into four repositories:

| Repository | Description |
| :--- | :--- |
| [**leapkit/core**](https://github.com/leapkit/core) | Core Go packages (`server`, `server/session`, `assets`, `db`, `render`, `form`, `form/validate`, `env`) |
| [**leapkit/tools**](https://github.com/leapkit/tools) | Developer CLI tools (`dev`, `db`, `importmap`) invoked via Go 1.24+ `go tool` |
| [**leapkit/template**](https://github.com/leapkit/template) | Starter project template with routing, Gomponents, SQLite, migrations, plain CSS, and a Debian `Dockerfile` |
| [**leapkit/new**](https://github.com/leapkit/new) | Zero-install project scaffolder (`go run go.leapkit.dev/new@latest`) |

## What's Inside Core?

- [**Routing & Server**](/core/routing.html) — `server.New`, route grouping, inline `Router.With`, typed context keys (`server.NewKey[T]`), shared `server.Services`, safe timeouts, and graceful `ListenAndServe(ctx)`.
- [**Session**](/core/session.html) — Cookie-based sessions, `session.Clear`, nil-safe typed flashes, sliding inactivity `session.Timeout`, and `MintCookie` / `WithTestSession` helpers.
- [**Errors**](/core/errors.html) — Custom status pages with `WithErrorMessage` and full request-aware error handling with `WithErrorHandler`.
- [**Assets**](/core/assets.html) — Concurrency-safe fingerprinting, import maps, pooled gzip compression, and immutable production caching via `Manager.Handler`.
- [**Forms & Validation**](/core/forms.html) — Struct decoding (including nested structs, slices, and HTML checkboxes), opt-in UUID/date/comma-int decoders, and composable field/file validators.
- [**Database**](/core/database.html) — SQLite3 and PostgreSQL connection helpers (`db.ConnectionFn`, `db.Params`), database creation/dropping, and embedded SQL migrations.
- [**Rendering**](/core/rendering.html) — Template-engine-agnostic buffered HTML rendering (`render.OK`, `render.HTML`, `render.Node`) for Gomponents, `html/template`, or `templ`, plus `render.TemplateFS` for live disk reloading.
- [**Environment Variables**](/core/environment.html) — Explicit `env.Load` without `init()` side effects.

Ready to build? Head over to [**Getting Started**](/start.html) to scaffold your first app in under a minute.
