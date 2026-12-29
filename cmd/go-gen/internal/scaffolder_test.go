package internal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScaffoldProjectCreatesProjectStructure(t *testing.T) {
	root := t.TempDir()

	result, err := ScaffoldProject(root, "example.com/catalog")
	if err != nil {
		t.Fatalf("ScaffoldProject() error = %v", err)
	}

	if !result.CreatedGoMod {
		t.Fatal("expected go.mod to be created")
	}
	if result.ModulePath != "example.com/catalog" {
		t.Fatalf("module path = %q, want %q", result.ModulePath, "example.com/catalog")
	}

	for _, directory := range scaffoldDirectories {
		path := filepath.Join(root, directory)
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("directory %s was not created: %v", directory, err)
		}
		if !info.IsDir() {
			t.Fatalf("%s is not a directory", directory)
		}
		if !strings.HasPrefix(directory, "tests/") {
			entries, err := os.ReadDir(path)
			if err != nil || len(entries) == 0 {
				t.Fatalf("application directory %s must contain starter code: %v", directory, err)
			}
		}
	}

	content, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	wantGoMod := "module example.com/catalog\n\ngo 1.25.0\n\nrequire (\n\tgithub.com/gofiber/fiber/v2 v2.52.12\n\tgithub.com/google/uuid v1.6.0\n\tgithub.com/stretchr/testify v1.11.1\n\tgorm.io/driver/sqlite v1.6.0\n\tgorm.io/gorm v1.31.1\n)\n"
	if string(content) != wantGoMod {
		t.Fatalf("unexpected go.mod content:\n%s", content)
	}
}

func TestScaffoldPreservesCustomFilesOnRepeat(t *testing.T) {
	root := t.TempDir()
	if _, err := ScaffoldProject(root, "example.com/app"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "main.go")
	custom := []byte("package main\n// user customization\nfunc main() {}\n")
	if err := os.WriteFile(path, custom, 0644); err != nil {
		t.Fatal(err)
	}
	result, err := ScaffoldProject(root, "example.com/ignored")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.CreatedFiles) != 0 {
		t.Fatalf("repeat init created files: %v", result.CreatedFiles)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != string(custom) {
		t.Fatal("init changed existing main.go")
	}
}

func TestScaffoldProjectPreservesExistingGoMod(t *testing.T) {
	root := t.TempDir()
	goModPath := filepath.Join(root, "go.mod")
	original := "module existing.example/app\n\ngo 1.24\n"
	if err := os.WriteFile(goModPath, []byte(original), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}

	result, err := ScaffoldProject(root, "ignored.example/app")
	if err != nil {
		t.Fatalf("ScaffoldProject() error = %v", err)
	}

	if !result.ExistingGoMod {
		t.Fatal("expected existing go.mod to be detected")
	}
	if result.CreatedGoMod {
		t.Fatal("did not expect existing go.mod to be recreated")
	}
	if result.ModulePath != "existing.example/app" {
		t.Fatalf("module path = %q, want %q", result.ModulePath, "existing.example/app")
	}

	content, err := os.ReadFile(goModPath)
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	if !strings.EqualFold(string(content), original) {
		t.Fatalf("go.mod was modified:\n%s", content)
	}
}

func TestPluralize(t *testing.T) {
	tests := map[string]string{
		"category": "categories",
		"product":  "products",
		"USER":     "users",
	}

	for input, want := range tests {
		if got := pluralize(input); got != want {
			t.Errorf("pluralize(%q) = %q, want %q", input, got, want)
		}
	}
}
