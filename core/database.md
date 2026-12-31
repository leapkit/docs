---
index: 2
title: "Database"
---

LeapKit's `db` package streamlines database setup, connection management, and SQL migrations on top of Go's standard `database/sql`, with built-in support for [**SQLite3**](https://www.sqlite.org/) and [**PostgreSQL**](https://www.postgresql.org/).

## Database Drivers

Import the driver package for your database engine in `main.go` (or your database package):

- **SQLite3**: `_ "github.com/mattn/go-sqlite3"`
- **PostgreSQL**: `_ "github.com/lib/pq"`

## Connecting to a Database

Use `db.ConnectionFn` to build a reusable `db.ConnFn` (`func() (*sql.DB, error)`) that manages a shared connection pool:

### SQLite3 (with pragmas via `db.Params`)

```go
package internal

import (
	"cmp"
	"os"

	"go.leapkit.dev/core/db"
	_ "github.com/mattn/go-sqlite3"
)

var DBFn = db.ConnectionFn(
	cmp.Or(os.Getenv("DATABASE_URL"), "database.db"),
	db.WithDriver("sqlite3"),
	db.Params(
		"_busy_timeout", "5000",
		"_journal_mode", "WAL",
		"_sync", "1",
		"_cache_size", "8192",
		"_txlock", "deferred",
	),
)
```

### PostgreSQL

By default, `db.ConnectionFn` uses the `postgres` driver:

```go
var DBFn = db.ConnectionFn(
	os.Getenv("DATABASE_URL"), // e.g. postgres://user:password@localhost:5432/myapp?sslmode=disable
)
```

Calling `DBFn()` returns the `*sql.DB` connection:

```go
conn, err := DBFn()
if err != nil {
	return err
}
```

## Creating & Dropping Databases

`db.Create(url)` and `db.Drop(url)` inspect the URL to determine whether to create or remove a SQLite file or PostgreSQL database:

```go
if err := db.Create(databaseURL); err != nil {
	return err
}

if err := db.Drop(databaseURL); err != nil {
	return err
}
```

During development, you can also run `go tool db create`, `go tool db drop`, and `go tool db reset` — see [Database Management CLI](/tools/database.html).

## Migrations

LeapKit tracks applied SQL migrations in a `schema_migrations` table and runs `.sql` files in timestamp order.

### Generating Migrations

Create timestamped SQL migration files with the [`db` CLI tool](/tools/database.html):

```sh
go tool db generate_migration create_users_table
```

### Running Embedded Migrations (`db.RunMigrations`)

Embed your migrations folder into the binary so production deploys run migrations without needing external files on disk:

```go
// internal/system/migrations.go
package system

import (
	"embed"
	"io/fs"
)

//go:embed migrations/*.sql
var rawMigrations embed.FS

var Migrations, _ = fs.Sub(rawMigrations, "migrations")
```

```go
// cmd/migrate/migrate.go
conn, err := internal.DBFn()
if err != nil {
	log.Fatal(err)
}

if err := db.RunMigrations(system.Migrations, conn); err != nil {
	log.Fatal(err)
}
```

### Running Migrations from Disk (`db.RunMigrationsDir`)

You can also run migrations directly from a directory path:

```go
if err := db.RunMigrationsDir("internal/system/migrations", conn); err != nil {
	log.Fatal(err)
}
```

### Transactions & `-- no-transaction`

By default, each migration file and its `schema_migrations` record run inside a single database transaction. If a statement fails or the process stops mid-migration, the database rolls back the entire file cleanly instead of leaving partial schema changes unrecorded.

For migrations containing statements that cannot run inside a transaction — such as `PRAGMA journal_mode = WAL` or `PRAGMA foreign_keys = OFF` in SQLite, or `CREATE INDEX CONCURRENTLY` in PostgreSQL — add a leading `-- no-transaction` comment line before the first SQL statement:

```sql
-- no-transaction
PRAGMA journal_mode = WAL;

CREATE TABLE IF NOT EXISTS users (
	id TEXT PRIMARY KEY,
	email TEXT NOT NULL
);
```

The directive is case-insensitive (`-- no-transaction` or `--no-transaction`) and may appear after blank lines or other leading `--` line comments, but must appear before any SQL statement or block comment (`/* ... */`).
