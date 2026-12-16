---
title: Environment Variables
index: 5
---

LeapKit's `env` package (`go.leapkit.dev/core/env`) loads variables from `.env` files explicitly — without `init()` side effects — so configuration is predictable and never overwrites real environment variables set by Docker, CI, or your shell.

## Loading `.env` Explicitly

Call `env.Load()` at the start of `main()`:

```go
package main

import (
	"log/slog"

	"go.leapkit.dev/core/env"
)

func main() {
	if err := env.Load(); err != nil {
		slog.Error("loading .env file", "error", err)
	}

	// Read os.Getenv(...) after env.Load()
}
```

### Key Behaviors

- **Default path**: Calling `env.Load()` with no arguments loads `".env"`.
- **Missing files are ignored**: In production, where `.env` does not exist and variables come from the platform, `env.Load()` returns `nil`.
- **Never overwrites existing variables**: `env.Load()` only sets variables that are not already present in the process environment (`os.LookupEnv`).
- **Multiple files & precedence**: Pass multiple paths in priority order — earlier files take precedence over later ones:

```go
// .env.local overrides .env; real process env vars override both.
_ = env.Load(".env.local", ".env")
```

> **Tip:** Read `os.Getenv(...)` inside functions (such as `internal.New()`) rather than package-level `var` initializers so `env.Load()` in `main()` always runs first.

## `.env` File Format

The starter template ships with a `.env` file for local development:

```dotenv
DATABASE_URL="database.db"
GO_ENV="development"
HOST="0.0.0.0"
PORT="3000"
SESSION_SECRET="secret"
SESSION_NAME="leapkit_session"
```

### Supported Syntax

- **Comments**: Lines starting with `#` and blank lines are ignored.
- **`export` prefix**: Optional `export KEY=value` lines are supported.
- **Quotes**: Single-quoted (`'value'`) and double-quoted (`"value"`) values are unquoted automatically.
- **Multi-line values**: Double-quoted values can span multiple lines:

```dotenv
# Comments are ignored
export PORT=8080

PRIVATE_KEY="-----BEGIN RSA PRIVATE KEY-----
MIIEpAIBAAKCAQEAqTmwQppL07nBl/0TEQ5sHcqj/Iz9BmuaaEu26jMXYt1QttHn
-----END RSA PRIVATE KEY-----"
```
