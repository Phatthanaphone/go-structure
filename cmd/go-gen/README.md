# Go Test Generator CLI Tool

A CLI tool to automatically generate and update test files for Go projects following clean architecture patterns.

## Quick Reference

| Command | When to Use |
|---------|-------------|
| `new` | Create a new project and starter code |
| `init` | Create a new Go project folder structure |
| `go-gen-test-all` | First time setup - generate all tests |
| `go-gen-module` | Add tests for one specific new module |
| `go-update-module` | After adding new functions to existing module |
| `go-gen-update-all` | Check all modules for updates needed |


## Overview

This CLI tool scans your project's `internal/` directory structure and automatically generates comprehensive test files for:
- Controllers (HTTP handlers)
- Services (business logic)
- Repositories (data access layer)

## Installation

Install the CLI without cloning the repository:

```bash
go install github.com/Phatthanaphone/go-structure/cmd/go-gen@latest
```

Create a new project and starter code:

```bash
go-gen new my-api --module example.com/my-user/my-api
```

The complete user guide is available in the repository root README.


## Available Commands

### 1. `go-gen-test-all`

Generate complete test files for all modules that don't have tests yet.

```bash
go-gen go-gen-test-all
```

**What it does:**
- Scans `internal/controllers/` for all modules
- Checks if test files exist in `tests/unit/` and `tests/integration/`
- Generates missing test files with full CRUD coverage
- Skips modules that already have all test files

**Output example:**
```
🔍 Scanning for modules...

📋 Found 4 module(s): category, example, product, user

📝 Generating tests for "category"...
  ✅ Generated: tests/unit/controllers/category_controller_test.go
  ✅ Generated: tests/unit/services/category_service_test.go
  ✅ Generated: tests/integration/category_repository_test.go

⏭️  Skipping user (tests already exist)

╔════════════════════════════════════════════════════════╗
║  ✅ Generated: 1 module(s)                             ║
║  ⏭️  Skipped: 3 module(s)                             ║
╚════════════════════════════════════════════════════════╝
```

### 2. `go-gen-module`

Interactive mode to generate tests for a specific module.

```bash
go-gen go-gen-module
```

**What it does:**
- Lists all available modules with their test status
- Prompts you to enter a module name
- Generates test files for the selected module

**Usage:**
```
📋 Available Modules:
  • category        (❌ tests missing)
  • example         (✅ tests exist)
  • product         (✅ tests exist)
  • user            (✅ tests exist)

Enter module name to generate tests (or 'cancel' to exit): category

📝 Generating tests for "category"...
  ✅ Generated: tests/unit/controllers/category_controller_test.go
  ✅ Generated: tests/unit/services/category_service_test.go
  ✅ Generated: tests/integration/category_repository_test.go
```

### 3. `go-update-module`

Check and report missing test functions for a specific existing module.

```bash
go-gen go-update-module
```

**What it does:**
- Analyzes source files for all methods/functions
- Compares with existing test files
- Reports which test functions are missing
- Useful when you add new functions to existing modules

**Usage:**
```
📋 Available Modules:
  • category
  • example
  • product
  • user

Enter module name to update tests (or 'cancel' to exit): user

🔍 Analyzing module "user"...

  ✅ Controller tests - would add 6 new tests:
      • TestRegisterRoutes
      • TestList
      • TestGet
      • TestCreate
      • TestUpdate
      • TestDelete
  ⏭️  Service tests up to date
  ⏭️  Repository tests up to date

╔════════════════════════════════════════════════════════╗
║  ✅ Tests updated successfully!                        ║
╚════════════════════════════════════════════════════════╝
```

### 4. `go-gen-update-all`

Check and report updates needed for ALL modules at once.

```bash
go-gen go-gen-update-all
```

**What it does:**
- Scans all modules automatically
- Checks each module for missing test functions
- Reports status for every module
- Shows summary at the end

**Output example:**
```
🔍 Scanning all modules for updates...

📊 Found 5 module(s) to check

📋 Module: category
🔍 Analyzing module "category"...
  ✅ Controller tests - would add 6 new tests:
      • TestRegisterRoutes
      • TestList
      • TestGet
      • TestCreate
      • TestUpdate
      • TestDelete
  ⏭️  Service tests up to date
  ⏭️  Repository tests up to date

📋 Module: user
🔍 Analyzing module "user"...
  ✅ Controller tests - would add 6 new tests
  ⏭️  Service tests up to date
  ⏭️  Repository tests up to date

╔════════════════════════════════════════════════════════╗
║  📊 Total modules checked: 5                           ║
╚════════════════════════════════════════════════════════╝
```

## Generated Test Structure

For each module (e.g., `product`), the following test files are generated:

### 1. Controller Tests
**File:** `tests/unit/controllers/{module}_controller_test.go`

**Includes:**
- Mock service implementation
- HTTP endpoint tests using Fiber test utilities
- Tests for: Create, Get, List, Update, Delete
- Status code assertions (201, 200, 204)

### 2. Service Tests
**File:** `tests/unit/services/{module}_service_test.go`

**Includes:**
- Mock repository implementation
- Business logic tests
- Tests for: Create, Get, Get_NotFound, Update, Delete
- Interface compliance checks

### 3. Repository Tests
**File:** `tests/integration/{module}_repository_test.go`

**Includes:**
- SQLite in-memory database setup
- Real database operation tests
- Tests for: Create, FindByID, FindAll, Update, Delete
- GORM integration tests

## Workflow Examples

### Scenario 1: New Project Setup
```bash
# Generate all test files at once
go-gen go-gen-test-all

# Run all tests to verify
go test ./tests/... -v
```

### Scenario 2: Adding a New Module
```bash
# 1. Create your source files:
#    - internal/controllers/order_controller.go
#    - internal/services/order_service.go
#    - internal/repositories/order_repository.go
#    - internal/models/order.go
#    - internal/requests/order_request.go

# 2. Generate tests for the new module
go-gen go-gen-module
# Enter: order

# 3. Run tests
go test ./tests/unit/controllers/order_controller_test.go -v
```

### Scenario 3: Adding New Functions to Existing Module
```bash
# 1. Add new function to internal/services/user_service.go
#    func (s *userService) GetByEmail(email string) (*models.User, error) { ... }

# 2. Check what tests are missing
go-gen go-update-module
# Enter: user

# 3. The tool reports missing test: TestUserService_GetByEmail

# 4. Manually add the test function or wait for future auto-append feature
```

### Scenario 4: Checking All Modules for Updates
```bash
# Check all modules at once
go-gen go-gen-update-all

# Review the output to see which modules need attention
```

## Test File Locations

```
tests/
├── unit/
│   ├── controllers/
│   │   ├── category_controller_test.go
│   │   ├── example_controller_test.go
│   │   ├── product_controller_test.go
│   │   └── user_controller_test.go
│   └── services/
│       ├── category_service_test.go
│       ├── example_service_test.go
│       ├── product_service_test.go
│       └── user_service_test.go
└── integration/
    ├── category_repository_test.go
    ├── example_repository_test.go
    ├── product_repository_test.go
    └── user_repository_test.go
```

## Running Tests

### Run All Tests
```bash
go test ./tests/... -v
```

### Run Specific Test Category
```bash
# Controller tests only
go test ./tests/unit/controllers/... -v

# Service tests only
go test ./tests/unit/services/... -v

# Integration tests only
go test ./tests/integration/... -v
```

### Run Specific Module Tests
```bash
# Test specific module
go test -run TestProductController ./tests/unit/controllers/... -v
go test -run TestUserService ./tests/unit/services/... -v
```

### Run with Coverage
```bash
go test ./tests/... -cover

# Generate coverage report
go test ./tests/... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

## Requirements

The CLI tool expects your project to follow this structure:

```
internal/
├── controllers/
│   └── {module}_controller.go    # Required
├── services/
│   └── {module}_service.go       # Required
├── repositories/
│   └── {module}_repository.go    # Required
├── models/
│   └── {module}.go               # Required
└── requests/
    └── {module}_request.go       # Required
```

## Notes

- **Case-insensitive:** Module names are case-insensitive (`Product` = `product`)
- **Idempotent:** Running commands multiple times is safe (won't overwrite existing tests)
- **Detection:** The tool scans `internal/controllers/*.go` to detect modules
- **Validation:** All 5 source files must exist before tests are generated

## Troubleshooting

### "No modules found"
- Ensure you have controller files in `internal/controllers/`
- Files must follow naming pattern: `{module}_controller.go`

### "Tests already exist"
- The tool skips modules that already have test files
- Use `go-update-module` to check for missing test functions instead

### Import errors in generated tests
- Run `go mod tidy` after generating tests
- Ensure all dependencies are installed

## Future Enhancements

- [ ] Auto-append missing test functions to existing files
- [ ] Support for custom test templates
- [ ] Configuration file support (.go-gen.yaml)
- [ ] Automatic test execution after generation
- [ ] Support for other testing frameworks
