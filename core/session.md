---
index: 8
title: "Session"
---

LeapKit's `server/session` package manages cookie-based sessions using [gorilla/sessions](https://github.com/gorilla/sessions), with ergonomic helpers for reading/writing values, expiring sessions, nil-safe string flashes, sliding inactivity timeouts, CLI cookie minting, and unit testing.

## Setup

Enable sessions on your server with `server.WithSession`:

```go
r := server.New(
	server.WithSession(
		sessionSecret,
		sessionName,
		session.WithSecure(os.Getenv("GO_ENV") == "production"),
		session.WithSameSite(http.SameSiteLaxMode),
		session.WithMaxAge(86400 * 7),
	),
)
```

### Cookie Options

| Option | Description |
| :--- | :--- |
| `session.WithDomain(domain)` | Sets the cookie `Domain` (useful for sharing sessions across subdomains) |
| `session.WithPath(path)` | Sets the cookie `Path` |
| `session.WithMaxAge(seconds)` | Sets the cookie `MaxAge` (`< 0` deletes immediately) |
| `session.WithHTTPOnly(bool)` | Sets the `HttpOnly` flag (default: `true`) |
| `session.WithSecure(bool)` | Sets the `Secure` flag (enable in production over HTTPS) |
| `session.WithSameSite(mode)` | Sets `SameSite` policy (default: `http.SameSiteLaxMode`) |

## Reading, Writing & Clearing Values

Use the package helpers to work with session values safely without manual context assertions:

```go
// Store a value (automatically saved when the response is written)
if err := session.Set(r, w, "user_id", user.ID); err != nil {
	server.Error(w, err, http.StatusInternalServerError)
	return
}

// Read a value
val, exists, err := session.Get(r, "user_id")

// Delete a single key
_ = session.Delete(r, w, "user_id")

// Logout / auth failure: wipe all values, expire the cookie (MaxAge = -1), and save
if err := session.Clear(r, w); err != nil {
	slog.Error("clearing session", "error", err)
}
```

> **Note:** Sessions are automatically persisted when any response header or body is written. Use `session.Save(r, w)` explicitly only before upgrades (such as WebSockets) or long-running streaming handlers.

If you need the underlying `*sessions.Session` directly, call `session.FromCtx(r.Context())`.

## Typed, Nil-Safe Flashes

Use `session.AddFlash`, `session.Flash`, and `session.Flashes` for one-time messages without panics or `[]any` type assertions:

```go
// Set a flash message (pass "" for the default flash key)
_ = session.AddFlash(r, "success", "Profile updated!")

// Consume the first string flash for a key (returns "" if missing or session is nil)
msg := session.Flash(r, "success")

// Or consume all string flashes for a key
msgs := session.Flashes(r, "error")
```

In Gomponents views, call `session.Flash(r, "success")` directly:

```go
if msg := session.Flash(r, "success"); msg != "" {
	// h.Div(h.Class("alert"), g.Text(msg))
}
```

`WithSession` also registers a nil-safe `flash(key)` helper in the request valuer for file-based template engines.

## Sliding Inactivity Timeout

Use `session.Timeout(duration, throttle, onExpire)` to expire inactive sessions without rewriting cookies on every rapid or HTMX request:

```go
r.Group("/app", func(app server.Router) {
	app.Use(session.Timeout(
		7*24*time.Hour, // expire after 7 days of inactivity
		time.Minute,    // refresh activity timestamp at most once per minute
		func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
		},
	))

	app.HandleFunc("GET /dashboard", dashboard.Show)
})
```

When a session expires, `Timeout` automatically calls `session.Clear(r, w)` and invokes `onExpire` (or returns `401 Unauthorized` if `onExpire` is `nil`).

## CLI Cookie Minting & Testing Helpers

### Minting Signed Cookies (`session.MintCookie`)

Local CLI tools and integration tests can mint valid signed cookies using the exact same configuration as `server.WithSession`:

```go
cookie, err := session.MintCookie(
	secret,
	"leapkit_session",
	map[string]any{"user_id": "42"},
	session.WithMaxAge(3600),
)
```

### Unit Testing Handlers (`session.WithTestSession`)

Attach a pre-populated session to an `*http.Request` in one line:

```go
req := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
req, sess := session.WithTestSession(req, map[string]any{
	"user_id": "42",
})
```

## Registering Custom Types

To store custom structs in a session cookie, register them with `gob` once at startup:

```go
type SessionUser struct {
	ID    string
	Email string
}

session.RegisterSessionTypes(SessionUser{})
```

> **Warning:** Keep cookie payloads small (RFC 6265 limits cookies to ~4 KB). Store identifiers like a user ID rather than large structs whenever possible.
