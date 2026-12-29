package internal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const defaultGoVersion = "1.25.0"

var scaffoldDirectories = []string{
	"config",
	"database",
	"errs",
	"internal/controllers",
	"internal/models",
	"internal/repositories",
	"internal/requests",
	"internal/responses",
	"internal/services",
	"logs",
	"middleware",
	"migrations",
	"paginates",
	"responses",
	"routes",
	"tests/integration",
	"tests/unit/controllers",
	"tests/unit/services",
	"validation",
}

// ScaffoldResult describes what the project initializer created.
type ScaffoldResult struct {
	ModulePath    string
	CreatedGoMod  bool
	CreatedDirs   []string
	CreatedFiles  []string
	ExistingGoMod bool
}

// ScaffoldProject creates the standard go-structure project directories.
// Existing directories and an existing go.mod are preserved.
func ScaffoldProject(root, modulePath string) (*ScaffoldResult, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve project directory: %w", err)
	}

	modulePath = strings.TrimSpace(modulePath)
	if modulePath == "" {
		modulePath = filepath.Base(root)
	}
	if strings.ContainsAny(modulePath, " \t\r\n") {
		return nil, fmt.Errorf("module path cannot contain whitespace")
	}

	result := &ScaffoldResult{ModulePath: modulePath}

	for _, directory := range scaffoldDirectories {
		path := filepath.Join(root, directory)
		if _, err := os.Stat(path); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			return nil, fmt.Errorf("inspect %s: %w", directory, err)
		}

		if err := os.MkdirAll(path, 0o755); err != nil {
			return nil, fmt.Errorf("create %s: %w", directory, err)
		}
		result.CreatedDirs = append(result.CreatedDirs, directory)
	}

	goModPath := filepath.Join(root, "go.mod")
	if content, err := os.ReadFile(goModPath); err == nil {
		result.ExistingGoMod = true
		result.ModulePath = modulePathFromGoMod(string(content), modulePath)
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("read go.mod: %w", err)
	} else {
		goMod := fmt.Sprintf("module %s\n\ngo %s\n\nrequire (\n\tgithub.com/gofiber/fiber/v2 v2.52.12\n\tgithub.com/google/uuid v1.6.0\n\tgithub.com/stretchr/testify v1.11.1\n\tgorm.io/driver/sqlite v1.6.0\n\tgorm.io/gorm v1.31.1\n)\n", modulePath, defaultGoVersion)
		if err := os.WriteFile(goModPath, []byte(goMod), 0o644); err != nil {
			return nil, fmt.Errorf("create go.mod: %w", err)
		}
		result.CreatedGoMod = true
	}

	createdFiles, err := createStarterFiles(root, result.ModulePath)
	if err != nil {
		return nil, err
	}
	result.CreatedFiles = createdFiles

	return result, nil
}

func modulePathFromGoMod(content, fallback string) string {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			modulePath := strings.TrimSpace(strings.TrimPrefix(line, "module "))
			if modulePath != "" {
				return modulePath
			}
		}
	}
	return fallback
}
