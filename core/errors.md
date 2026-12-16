---
index: 6
title: "Errors"
---

LeapKit provides simple helpers (`server.Error` and `server.Errorf`) for returning HTTP errors from handlers, along with two levels of customization: static per-status pages (`WithErrorMessage`) and a full request-aware error handler (`WithErrorHandler`).

## Returning Errors from Handlers

Use `server.Error` or `server.Errorf` to log an error and write an HTTP error response in one call:

```go
func Show(w http.ResponseWriter, r *http.Request) {
	item, err := store.Find(r.PathValue("id"))
	if err != nil {
		server.Error(w, err, http.StatusNotFound)
		return
	}

	// Formatted error message:
	if err := renderItem(w, item); err != nil {
		server.Errorf(w, http.StatusInternalServerError, "rendering item: %v", err)
		return
	}
}
```

By default, `server.Error` logs the error with `slog.Error`, detects the `Content-Type` (`text/html` or `text/plain`), sets `X-Content-Type-Options: nosniff`, and writes either the configured status page or the error text.

## Custom Error Handler (`WithErrorHandler`)

For full control — such as structured `slog` logging with request metadata, redacting internal `5xx` details in production, or returning HTMX-friendly error fragments/toasts — register an `ErrorHandler` via `server.WithErrorHandler`:

```go
r := server.New(
	server.WithErrorHandler(func(w http.ResponseWriter, r *http.Request, status int, err error) {
		slog.Error("request error",
			"status", status,
			"method", r.Method,
			"path", r.URL.Path,
			"error", err,
		)

		msg := err.Error()
		if status >= http.StatusInternalServerError && os.Getenv("GO_ENV") == "production" {
			msg = "Something went wrong. Please try again."
		}

		if r.Header.Get("HX-Request") == "true" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(status)
			fmt.Fprintf(w, `<div class="toast-error">%s</div>`, template.HTMLEscapeString(msg))
			return
		}

		http.Error(w, msg, status)
	}),
)
```

`WithErrorHandler` is automatically invoked by `server.Error`, `server.Errorf`, and LeapKit's built-in 404 catch-all handler — even when middleware (like `WithSession`) wraps the `http.ResponseWriter`.

## Static Status Messages & HTML Pages (`WithErrorMessage`)

If you only need custom static text or HTML pages for specific status codes (such as `404` or `500`), use `server.WithErrorMessage`:

```go
r := server.New(
	server.WithErrorMessage(
		http.StatusNotFound,
		"Oops! We couldn't find the page you were looking for.",
	),
	server.WithErrorMessage(
		http.StatusInternalServerError,
		error500HTML(),
	),
)
```

LeapKit inspects the message content automatically and sets `Content-Type` to `text/html` for HTML strings or `text/plain` for plain text.
