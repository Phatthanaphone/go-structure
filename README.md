# go-structure

Create a Go API with a layered folder structure, example CRUD endpoints, and tests using the `go-gen` CLI.

## Quick start

You need Go 1.25 or newer and a C compiler for SQLite.

### 1. Install the CLI

```bash
go install github.com/Phatthanaphone/go-structure/cmd/go-gen@main
```

### 2. Check the version

```bash
go-gen version
```

The command prints the installed module version. If the command is not found, add Go's binary directory to your PATH on macOS or Linux with `export PATH="$(go env GOPATH)/bin:$PATH"`.

### 3. Create a project

Replace `your-name` with your GitHub username or use your preferred Go module path.

```bash
go-gen new my-api --module github.com/your-name/my-api
```

### 4. Enter the project

```bash
cd my-api
```

### 5. Download dependencies

```bash
go mod tidy
```

### 6. Run tests

```bash
go test ./...
```

### 7. Start the API

```bash
go run .
```

### 8. Try the example

In another terminal, check the health endpoint and create an example record.

```bash
curl http://localhost:8080/health
```

```bash
curl -H 'Content-Type: application/json' -d '{"name":"My product"}' http://localhost:8080/examples/
```

New projects use UUID v4 IDs. API errors contain a stable code, message and optional field errors. Install with `@main` until a new versioned release is published; `@latest` still resolves to the older tagged release.

For an existing project with integer IDs, back up the database, add UUID columns, backfill a UUID for every record, update foreign keys and indexes, then switch the model, repository, service, routes and clients to UUIDs. Check every relationship before removing numeric columns. The CLI does not change existing data or rewrite existing files.

## Available commands

Run these inside your project directory unless creating a new project.

| Command | Purpose |
| --- | --- |
| `go-gen version` | Show the installed version |
| `go-gen new my-api` | Create a new project |
| `go-gen init github.com/your-name/my-api` | Scaffold the current directory |
| `go-gen go-gen-test-all` | Generate missing tests for all existing modules |
| `go-gen go-gen-module` | Select an existing module to generate tests |
| `go-gen go-update-module` | Update tests for a selected module |
| `go-gen go-gen-update-all` | Update tests across modules |
| `go-gen go-gen-setup` | Alias for init |

## Proposed generators

These commands are proposals and are unavailable in the current CLI.

| Proposed command | Purpose |
| --- | --- |
| `go-gen generate module product` | Generate a complete CRUD module and tests |
| `go-gen generate controller product` | Generate the HTTP controller |
| `go-gen generate service product` | Generate business logic |
| `go-gen generate repository product` | Generate database access |
| `go-gen generate model product` | Generate the model |
| `go-gen generate request product` | Generate request DTOs |
| `go-gen generate response product` | Generate response DTOs |
| `go-gen generate tests product` | Generate tests for an existing module |

## New module generation

Proposed command for a future release

```bash
go-gen generate product
```

This command would create the product model, requests, response DTO, repository,
service, controller, and unit and integration tests. It is not available in
the current CLI.

For now, create the source files first, then generate missing tests from the
project root.

```bash
go-gen go-gen-test-all
```
