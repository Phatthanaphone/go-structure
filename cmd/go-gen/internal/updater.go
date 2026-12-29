package internal

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
)

// Updater handles updating existing test files with new test functions
type Updater struct {
	scanner *Scanner
}

// NewUpdater creates a new updater instance
func NewUpdater() *Updater {
	return &Updater{
		scanner: NewScanner(),
	}
}

// UpdateModule updates test files for a module by adding missing tests
func (u *Updater) UpdateModule(module string) error {
	fmt.Printf("\n🔍 Analyzing module \"%s\"...\n\n", module)

	// Detect functions in source files
	controllerMethods, err := u.detectControllerMethods(module)
	if err != nil {
		return fmt.Errorf("failed to detect controller methods: %w", err)
	}

	serviceMethods, err := u.detectServiceMethods(module)
	if err != nil {
		return fmt.Errorf("failed to detect service methods: %w", err)
	}

	repoMethods, err := u.detectRepositoryMethods(module)
	if err != nil {
		return fmt.Errorf("failed to detect repository methods: %w", err)
	}

	// Update controller tests
	if err := u.updateControllerTests(module, controllerMethods); err != nil {
		return fmt.Errorf("failed to update controller tests: %w", err)
	}

	// Update service tests
	if err := u.updateServiceTests(module, serviceMethods); err != nil {
		return fmt.Errorf("failed to update service tests: %w", err)
	}

	// Update repository tests
	if err := u.updateRepositoryTests(module, repoMethods); err != nil {
		return fmt.Errorf("failed to update repository tests: %w", err)
	}

	return nil
}

// detectControllerMethods finds all handler methods in controller file
func (u *Updater) detectControllerMethods(module string) ([]string, error) {
	filePath := filepath.Join("internal", "controllers", module+"_controller.go")
	return u.parseMethods(filePath, "Controller")
}

// detectServiceMethods finds all methods in service interface
func (u *Updater) detectServiceMethods(module string) ([]string, error) {
	filePath := filepath.Join("internal", "services", module+"_service.go")
	return u.parseInterfaceMethods(filePath, module+"Service")
}

// detectRepositoryMethods finds all methods in repository interface
func (u *Updater) detectRepositoryMethods(module string) ([]string, error) {
	filePath := filepath.Join("internal", "repositories", module+"_repository.go")
	return u.parseInterfaceMethods(filePath, module+"Repository")
}

// parseMethods parses a Go file and extracts method names
func (u *Updater) parseMethods(filePath string, suffix string) ([]string, error) {
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, nil
	}

	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filePath, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	var methods []string
	for _, decl := range node.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok {
			if fn.Recv != nil && fn.Name.IsExported() {
				methods = append(methods, fn.Name.Name)
			}
		}
	}

	return methods, nil
}

// parseInterfaceMethods extracts method names from an interface
func (u *Updater) parseInterfaceMethods(filePath string, interfaceName string) ([]string, error) {
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, nil
	}

	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filePath, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	var methods []string
	for _, decl := range node.Decls {
		if genDecl, ok := decl.(*ast.GenDecl); ok && genDecl.Tok == token.TYPE {
			for _, spec := range genDecl.Specs {
				if typeSpec, ok := spec.(*ast.TypeSpec); ok {
					if interfaceType, ok := typeSpec.Type.(*ast.InterfaceType); ok {
						if typeSpec.Name.Name == interfaceName {
							for _, method := range interfaceType.Methods.List {
								for _, name := range method.Names {
									methods = append(methods, name.Name)
								}
							}
						}
					}
				}
			}
		}
	}

	return methods, nil
}

// getExistingTests parses test file and returns existing test function names
func (u *Updater) getExistingTests(filePath string) ([]string, error) {
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, nil
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	// Find all TestXxx functions using regex
	re := regexp.MustCompile(`func Test(\w+)`)
	matches := re.FindAllStringSubmatch(string(content), -1)

	var tests []string
	for _, match := range matches {
		if len(match) > 1 {
			tests = append(tests, match[1])
		}
	}

	return tests, nil
}

// findMissingTests compares source methods with existing tests
func (u *Updater) findMissingTests(sourceMethods []string, existingTests []string) []string {
	existingMap := make(map[string]bool)
	for _, test := range existingTests {
		// Remove "Test" prefix and module name to get method name
		existingMap[test] = true
	}

	var missing []string
	for _, method := range sourceMethods {
		testName := method
		if !existingMap[testName] {
			missing = append(missing, method)
		}
	}

	return missing
}

// updateControllerTests updates controller test file with missing tests
func (u *Updater) updateControllerTests(module string, methods []string) error {
	testFilePath := filepath.Join("tests", "unit", "controllers", module+"_controller_test.go")

	existingTests, _ := u.getExistingTests(testFilePath)
	missingMethods := u.findMissingTests(methods, existingTests)

	if len(missingMethods) == 0 {
		fmt.Printf("  ⏭️  Controller tests up to date\n")
		return nil
	}

	// For now, just report what would be added
	fmt.Printf("  ✅ Controller tests - would add %d new tests:\n", len(missingMethods))
	for _, method := range missingMethods {
		fmt.Printf("      • Test%s\n", method)
	}

	// TODO: Implement actual appending of test functions
	return nil
}

// updateServiceTests updates service test file with missing tests
func (u *Updater) updateServiceTests(module string, methods []string) error {
	testFilePath := filepath.Join("tests", "unit", "services", module+"_service_test.go")

	existingTests, _ := u.getExistingTests(testFilePath)
	missingMethods := u.findMissingTests(methods, existingTests)

	if len(missingMethods) == 0 {
		fmt.Printf("  ⏭️  Service tests up to date\n")
		return nil
	}

	fmt.Printf("  ✅ Service tests - would add %d new tests:\n", len(missingMethods))
	for _, method := range missingMethods {
		fmt.Printf("      • Test%s\n", method)
	}

	return nil
}

// updateRepositoryTests updates repository test file with missing tests
func (u *Updater) updateRepositoryTests(module string, methods []string) error {
	testFilePath := filepath.Join("tests", "integration", module+"_repository_test.go")

	existingTests, _ := u.getExistingTests(testFilePath)
	missingMethods := u.findMissingTests(methods, existingTests)

	if len(missingMethods) == 0 {
		fmt.Printf("  ⏭️  Repository tests up to date\n")
		return nil
	}

	fmt.Printf("  ✅ Repository tests - would add %d new tests:\n", len(missingMethods))
	for _, method := range missingMethods {
		fmt.Printf("      • Test%s\n", method)
	}

	return nil
}
