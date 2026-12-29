# go-structure

go-structure is a Go CLI that generates and updates tests for projects that follow a layered Go architecture.

It detects modules from internal/controllers/ and generates tests for:

- HTTP controllers
- Business services
- Database repositories

The CLI is designed to be installed once and run from the root of another Go project. Users do not need to clone this repository.

## Quick start

Install the CLI:

    go install github.com/Phatthanaphone/go-structure/cmd/go-gen@latest

Go installs the executable as go-gen.

Create a new project directory and initialize its structure in one command:

    go-gen new my-api --module example.com/my-user/my-api

If you omit the module path, the project directory name is used:

    go-gen new my-api

Then enter the generated project:

    cd my-api

The init command creates the standard directories, a go.mod file, and a working example CRUD module with starter tests:

    go mod tidy
    go test ./...

You can run the starter API with:

    go run .

## Requirements

- Go 1.25 or a compatible newer Go version
- An empty directory or an existing Go project
- The project must follow the directory and naming conventions described below when generating tests

## Expected project structure

The CLI scans the current working directory. Always run it from your project's root directory, where go.mod is located.

The minimum source structure is:

    your-project/
    ├── go.mod
    ├── internal/
    │   ├── controllers/
    │   │   └── product_controller.go
    │   ├── services/
    │   │   └── product_service.go
    │   ├── repositories/
    │   │   └── product_repository.go
    │   ├── models/
    │   │   └── product.go
    │   └── requests/
    │       └── product_request.go
    └── tests/

The module name is taken automatically from go.mod. For example:

    module github.com/example/my-api

Generated tests import packages using that module path:

    github.com/example/my-api/internal/services

## Module naming conventions

For a module named product, the CLI expects these files:

| Layer | Expected file |
|---|---|
| Controller | internal/controllers/product_controller.go |
| Service | internal/services/product_service.go |
| Repository | internal/repositories/product_repository.go |
| Model | internal/models/product.go |
| Request DTOs | internal/requests/product_request.go |

The controller filename is what the scanner uses to discover a module. A file is detected when it ends with _controller.go.

The generated templates assume conventional CRUD interfaces and request types such as:

    type ProductService interface {
        List() ([]models.Product, error)
        Get(id uint) (*models.Product, error)
        Create(req *requests.CreateProductRequest) (*models.Product, error)
        Update(id uint, req *requests.UpdateProductRequest) (*models.Product, error)
        Delete(id uint) error
    }

Your project can contain additional methods, but the generated starter tests are built around this CRUD pattern.

## Installation

### Install the latest version

    go install github.com/Phatthanaphone/go-structure/cmd/go-gen@latest

Confirm that the executable is available:

    go-gen

If your shell reports command not found, add Go's binary directory to your PATH.

Find the directory with:

    go env GOPATH

The executable is normally installed in:

    $(go env GOPATH)/bin

On macOS or Linux, add it for the current shell with:

    export PATH="$(go env GOPATH)/bin:$PATH"

Add the same line to ~/.zshrc or ~/.bashrc if you want it to persist.

### Install a specific branch or version

For the current development branch:

    go install github.com/Phatthanaphone/go-structure/cmd/go-gen@main

For a released version:

    go install github.com/Phatthanaphone/go-structure/cmd/go-gen@v1.0.0

## Commands

### new <project> [--module module-path]

Creates a new project directory, initializes the complete structure, writes starter source code, and generates an example CRUD module with tests.

    go-gen new my-api --module example.com/my-user/my-api

This is the recommended command for a new user. The target directory must not already contain files.

### init [module-path]

Creates the standard Go project structure in the current directory.

    go-gen init example.com/my-user/my-api

The command creates:

    config/
    database/
    errs/
    internal/controllers/
    internal/models/
    internal/repositories/
    internal/requests/
    internal/responses/
    internal/services/
    logs/
    middleware/
    migrations/
    paginates/
    responses/
    routes/
    tests/integration/
    tests/unit/controllers/
    tests/unit/services/
    validation/

It also creates go.mod when one does not already exist. Existing directories, files, and an existing go.mod are preserved.

The starter example includes:

    main.go
    .env.example
    .gitignore
    config/env.go
    database/sqlite.go
    errs/errors.go
    logs/loggers.go
    middleware/logging.go
    migrations/migrations.go
    paginates/pagination.go
    routes/fiber_routes.go
    validation/fiber.go
    validation/id.go
    internal/models/example.go
    internal/requests/example_request.go
    internal/responses/example_response.go
    internal/repositories/example_repository.go
    internal/services/example_service.go
    internal/controllers/example_controller.go
    responses/handle_responses.go
    tests/unit/controllers/example_controller_test.go
    tests/unit/services/example_service_test.go
    tests/integration/example_repository_test.go

After initialization, use the example module as a reference, add your own modules, and run go-gen-test-all to generate their tests.

Every application folder contains working code. The starter wires configuration,
SQLite, migrations, JSON logging, HTTP routes, validation, pagination, errors,
and response DTOs into the example API. SQLite requires CGO and a C compiler.
APP_PORT defaults to 8080; DATABASE_DSN defaults to app.db. Set these in your
environment; .env.example is documentation and is not loaded automatically.

Check the API with curl http://localhost:8080/health after running go run .
The generated README contains CRUD request examples.

This is a development starter: pagination currently slices results in memory,
and migrations use AutoMigrate. Existing source files are never replaced by
init; to see the fully wired updated example, generate a fresh project directory.

Check the installed release with:

    go-gen version

### go-gen-test-all

Generates all missing controller, service, and repository tests.

    go-gen go-gen-test-all

The command:

1. Scans internal/controllers/ for files ending in _controller.go.
2. Treats each matching filename as a module.
3. Checks whether the module's test files already exist.
4. Creates missing test directories and files.
5. Skips test files that already exist.

For a product module, the generated files are:

    tests/
    ├── unit/
    │   ├── controllers/
    │   │   └── product_controller_test.go
    │   └── services/
    │       └── product_service_test.go
    └── integration/
        └── product_repository_test.go

This is the recommended command for a first-time setup or after adding several new modules.

### go-gen-module

Interactively generates tests for one module.

    go-gen go-gen-module

The CLI displays the detected modules and asks you to choose one:

    Available Modules:
      • product (✅ tests exist)
      • order   (❌ tests missing)

    Enter module name to generate tests (or 'cancel' to exit): order

Use this when you add one new module and do not want to scan or generate tests for every module.

### go-update-module

Checks one existing module for source methods that do not have corresponding tests.

    go-gen go-update-module

The command interactively asks which module to analyze. It checks controller methods, service interface methods, and repository interface methods, then adds missing test functions to the existing test files.

Use this after adding a new method to an existing module.

### go-gen-update-all

Checks every detected module for missing test functions.

    go-gen go-gen-update-all

This is useful before opening a pull request or after making changes across several modules.

### go-gen-setup

    go-gen go-gen-setup

This is a compatibility alias for init. Prefer:

    go-gen init

## Typical workflows

### New project setup

    # Install once
    go install github.com/Phatthanaphone/go-structure/cmd/go-gen@latest

    # Create the project and all starter files
    go-gen new my-api --module example.com/my-user/my-api

    # Enter the generated project
    cd my-api

    # Download dependencies and run tests
    go mod tidy
    go test ./tests/... -v

### Add a new module

Create the expected source files first:

    internal/controllers/order_controller.go
    internal/services/order_service.go
    internal/repositories/order_repository.go
    internal/models/order.go
    internal/requests/order_request.go

Then generate tests for the new module:

    go-gen go-gen-module

Select order when prompted, or use the all-module command:

    go-gen go-gen-test-all

### Add methods to an existing module

After adding methods to a controller, service, or repository:

    go-gen go-update-module

Select the module that changed, review the generated test functions, and run:

    go test ./tests/... -v

### Check the entire project

    go-gen go-gen-update-all
    go test ./...

## What gets generated

### Controller tests

Location:

    tests/unit/controllers/{module}_controller_test.go

Controller tests use Fiber's test utilities and cover the standard CRUD endpoints:

- Create
- Get
- List
- Update
- Delete

### Service tests

Location:

    tests/unit/services/{module}_service_test.go

Service tests use an in-memory mock repository and cover common business operations, including not-found behavior.

### Repository tests

Location:

    tests/integration/{module}_repository_test.go

Repository tests use an in-memory SQLite database and exercise real GORM operations such as create, find, update, and delete.

## Safety and generated files

- Existing test files are not overwritten by go-gen-test-all.
- The generator creates missing test directories automatically.
- Generated code is a starting point and should be reviewed for project-specific validation, authorization, edge cases, and database behavior.
- Always run gofmt and your test suite after generation:

    gofmt -w internal tests
    go test ./...

## Troubleshooting

### go-gen: command not found

Go's binary directory is not on your PATH.

    export PATH="$(go env GOPATH)/bin:$PATH"

Then open a new terminal or reload your shell configuration.

### No modules found in internal/controllers/

Run the command from the project root and confirm that the project contains files such as:

    internal/controllers/product_controller.go

The scanner does not search arbitrary directories or recursively discover modules.

### go.mod not found

Change to the directory containing your project's go.mod file before running the CLI.

### Generated tests do not compile

Check the following:

1. The module name in go.mod is correct.
2. The source packages use the expected directory names.
3. Request types are named Create{Module}Request and Update{Module}Request.
4. Service and repository interfaces expose the methods expected by the generated mocks.
5. Run gofmt and go test ./... to see the complete compiler error.

### The command reports an invalid module

The interactive commands only accept module names discovered from internal/controllers/*_controller.go. Check the controller filename and try again.

## Development

Clone the repository only when you want to contribute to the CLI itself:

    git clone https://github.com/Phatthanaphone/go-structure.git
    cd go-structure
    go test ./...

Run the CLI directly from the source checkout:

    go run ./cmd/go-gen go-gen-test-all

The installed-user workflow does not require cloning the repository.

## License

No license has been selected for this repository yet.
