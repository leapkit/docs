---
index: 2
title: "Database management"
---

The `db` tool (`go.leapkit.dev/tools/db`) provides CLI commands for creating, dropping, resetting, and migrating SQLite3 and PostgreSQL databases during development.

## Installation

If you created your project from `go.leapkit.dev/template`, `db` is already registered in `go.mod`. To add it to an existing project:

```sh
go get -tool go.leapkit.dev/tools/db@latest
```

## Configuration

`go tool db` loads `.env` automatically (via `go.leapkit.dev/core/env.Load`) and reads `DATABASE_URL` (defaulting to `database.db?_timeout=5000&_sync=1` if unset). Real environment variables always take precedence over `.env`.

```dotenv
# .env (SQLite3)
DATABASE_URL="database.db"

# or PostgreSQL
# DATABASE_URL="postgres://user:password@localhost:5432/myapp?sslmode=disable"
```

## Commands

### Creating a Database

```sh
go tool db create
# ✅ Database created successfully
```

### Dropping a Database

Permanently deletes the database — use with caution:

```sh
go tool db drop
# ✅ Database dropped successfully
```

### Resetting a Database

Drops the database, recreates it, and runs all pending migrations:

```sh
go tool db reset
# ✅ Database reset successfully
```

### Generating a Migration

Creates a new timestamped `.sql` migration file in `internal/system/migrations` (falling back to `internal/migrations` if present, or a custom directory via `--migration.folder`):

```sh
go tool db generate_migration create_users_table
# ✅ Migration file `20260102150405_create_users_table.sql` generated

go tool db generate_migration create_users_table --migration.folder=custom/path/migrations
```

### Running Migrations

Applies all pending `.sql` migrations in `internal/system/migrations` (falling back to `internal/migrations` if present, or a custom directory via `--migration.folder`). Each migration runs inside a transaction by default; add a leading `-- no-transaction` comment line to opt out for statements that cannot run inside a transaction (see [Database](/core/database.html)).

```sh
go tool db migrate
# ✅ Migrations ran successfully

go tool db migrate --migration.folder=custom/path/migrations
```
