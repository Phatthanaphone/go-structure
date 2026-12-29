package internal

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"
	"time"
)

// Generator handles test file generation
type Generator struct {
	scanner *Scanner
}

// ModuleStatus tracks which test files exist
type ModuleStatus struct {
	ControllerExists bool
	ServiceExists    bool
	RepositoryExists bool
	AllExist         bool
}

// NewGenerator creates a new generator instance
func NewGenerator() *Generator {
	return &Generator{
		scanner: NewScanner(),
	}
}

// CheckModuleStatus checks which test files exist for a module
func (g *Generator) CheckModuleStatus(module string) *ModuleStatus {
	basePath := "."

	controllerTest := filepath.Join(basePath, "tests", "unit", "controllers", module+"_controller_test.go")
	serviceTest := filepath.Join(basePath, "tests", "unit", "services", module+"_service_test.go")
	repoTest := filepath.Join(basePath, "tests", "integration", module+"_repository_test.go")

	status := &ModuleStatus{
		ControllerExists: fileExists(controllerTest),
		ServiceExists:    fileExists(serviceTest),
		RepositoryExists: fileExists(repoTest),
	}

	status.AllExist = status.ControllerExists && status.ServiceExists && status.RepositoryExists

	return status
}

// GenerateModule generates all test files for a module
func (g *Generator) GenerateModule(module string) error {
	// Ensure directories exist
	dirs := []string{
		filepath.Join("tests", "unit", "controllers"),
		filepath.Join("tests", "unit", "services"),
		filepath.Join("tests", "integration"),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	// Generate controller test
	if err := g.GenerateControllerTest(module); err != nil {
		return fmt.Errorf("failed to generate controller test: %w", err)
	}

	// Generate service test
	if err := g.GenerateServiceTest(module); err != nil {
		return fmt.Errorf("failed to generate service test: %w", err)
	}

	// Generate repository test
	if err := g.GenerateRepositoryTest(module); err != nil {
		return fmt.Errorf("failed to generate repository test: %w", err)
	}

	return nil
}

// generateControllerTest generates the controller test file
func (g *Generator) GenerateControllerTest(module string) error {
	templateData := g.getTemplateData(module)

	tmpl, err := template.New("controller").Parse(controllerTestTemplate)
	if err != nil {
		return err
	}

	filePath := filepath.Join("tests", "unit", "controllers", module+"_controller_test.go")

	if fileExists(filePath) {
		fmt.Printf("  ⏭️  Controller test already exists: %s\n", filePath)
		return nil
	}

	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := tmpl.Execute(file, templateData); err != nil {
		return err
	}

	fmt.Printf("  ✅ Generated: %s\n", filePath)
	return nil
}

// generateServiceTest generates the service test file
func (g *Generator) GenerateServiceTest(module string) error {
	templateData := g.getTemplateData(module)

	tmpl, err := template.New("service").Parse(serviceTestTemplate)
	if err != nil {
		return err
	}

	filePath := filepath.Join("tests", "unit", "services", module+"_service_test.go")

	if fileExists(filePath) {
		fmt.Printf("  ⏭️  Service test already exists: %s\n", filePath)
		return nil
	}

	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := tmpl.Execute(file, templateData); err != nil {
		return err
	}

	fmt.Printf("  ✅ Generated: %s\n", filePath)
	return nil
}

// generateRepositoryTest generates the repository test file
func (g *Generator) GenerateRepositoryTest(module string) error {
	templateData := g.getTemplateData(module)

	tmpl, err := template.New("repository").Parse(repositoryTestTemplate)
	if err != nil {
		return err
	}

	filePath := filepath.Join("tests", "integration", module+"_repository_test.go")

	if fileExists(filePath) {
		fmt.Printf("  ⏭️  Repository test already exists: %s\n", filePath)
		return nil
	}

	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := tmpl.Execute(file, templateData); err != nil {
		return err
	}

	fmt.Printf("  ✅ Generated: %s\n", filePath)
	return nil
}

// TemplateData holds data for templates
type TemplateData struct {
	Module        string
	ModuleName    string
	ModuleLower   string
	ModulePlural  string
	ModuleCapital string
	CreateRequest string
	UpdateRequest string
	Timestamp     string
}

func (g *Generator) getTemplateData(module string) *TemplateData {
	moduleCapital := capitalize(module)

	return &TemplateData{
		Module:        module,
		ModuleName:    getModuleName(),
		ModuleLower:   strings.ToLower(module),
		ModulePlural:  pluralize(module),
		ModuleCapital: moduleCapital,
		CreateRequest: "Create" + moduleCapital + "Request",
		UpdateRequest: "Update" + moduleCapital + "Request",
		Timestamp:     time.Now().Format("2006-01-02"),
	}
}

func pluralize(module string) string {
	module = strings.ToLower(module)
	switch module {
	case "category":
		return "categories"
	default:
		return module + "s"
	}
}

func capitalize(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// getModuleName reads the module name from go.mod
func getModuleName() string {
	cmd := exec.Command("go", "mod", "edit", "-json")
	output, err := cmd.Output()
	if err != nil {
		return "github.com/Phatthanaphone/go-structure" // fallback
	}

	var mod struct {
		Module struct {
			Path string `json:"Path"`
		} `json:"Module"`
	}

	if err := json.Unmarshal(output, &mod); err != nil {
		return "github.com/Phatthanaphone/go-structure" // fallback
	}

	return mod.Module.Path
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}
