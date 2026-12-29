package internal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Scanner detects modules from the project structure
type Scanner struct {
	basePath string
}

// NewScanner creates a new scanner instance
func NewScanner() *Scanner {
	return &Scanner{
		basePath: ".",
	}
}

// DetectModules scans internal/controllers/ to find all modules
func (s *Scanner) DetectModules() ([]string, error) {
	controllersPath := filepath.Join(s.basePath, "internal", "controllers")

	files, err := os.ReadDir(controllersPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read controllers directory: %w", err)
	}

	var modules []string
	for _, file := range files {
		if file.IsDir() {
			continue
		}

		name := file.Name()
		// Look for *_controller.go files
		if strings.HasSuffix(name, "_controller.go") {
			// Extract module name (e.g., product_controller.go -> product)
			module := strings.TrimSuffix(name, "_controller.go")
			modules = append(modules, module)
		}
	}

	return modules, nil
}

// ModuleFiles contains all file paths for a module
type ModuleFiles struct {
	Controller string
	Service    string
	Repository string
	Model      string
	Request    string
}

// GetModuleFiles returns all file paths for a given module
func (s *Scanner) GetModuleFiles(module string) *ModuleFiles {
	return &ModuleFiles{
		Controller: filepath.Join(s.basePath, "internal", "controllers", module+"_controller.go"),
		Service:    filepath.Join(s.basePath, "internal", "services", module+"_service.go"),
		Repository: filepath.Join(s.basePath, "internal", "repositories", module+"_repository.go"),
		Model:      filepath.Join(s.basePath, "internal", "models", module+".go"),
		Request:    filepath.Join(s.basePath, "internal", "requests", module+"_request.go"),
	}
}

// CheckModuleExists verifies if all source files exist for a module
func (s *Scanner) CheckModuleExists(module string) bool {
	files := s.GetModuleFiles(module)

	paths := []string{
		files.Controller,
		files.Service,
		files.Repository,
		files.Model,
		files.Request,
	}

	for _, path := range paths {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return false
		}
	}

	return true
}
