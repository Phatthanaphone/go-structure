package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/Phatthanaphone/go-structure/cmd/go-gen/internal"
)

const (
	colorReset  = "\033[0m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorRed    = "\033[31m"
	colorBlue   = "\033[34m"
	colorCyan   = "\033[36m"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "version", "--version":
		version := "development"
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
			version = info.Main.Version
		}
		fmt.Println("go-gen", version)
	case "new":
		newProject(os.Args[2:])
	case "generate":
		if len(os.Args) != 4 || os.Args[2] != "module" {
			fmt.Fprintln(os.Stderr, "Usage: go-gen generate module <name>")
			os.Exit(1)
		}
		if err := internal.GenerateCRUDModule(os.Args[3]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "go-gen-test-all":
		generateAll()
	case "go-gen-module":
		generateModule()
	case "go-update-module":
		updateModule()
	case "go-gen-update-all":
		updateAll()
	case "init", "go-gen-setup":
		setupModule(os.Args[2:])
	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(colorCyan + "╔════════════════════════════════════════════════════════╗" + colorReset)
	fmt.Println(colorCyan + "║          Go Test Generator CLI Tool                    ║" + colorReset)
	fmt.Println(colorCyan + "╚════════════════════════════════════════════════════════╝" + colorReset)
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  version - Show installed version")
	fmt.Println("  generate module <name> - Generate CRUD code and tests")
	fmt.Println("  " + colorGreen + "new <project> [--module path]" + colorReset + " - Create a new project")
	fmt.Println("  " + colorGreen + "init [module-path]" + colorReset + " - Create a new Go project structure")
	fmt.Println("  " + colorGreen + "go-gen-test-all" + colorReset + "     - Generate all missing test files")
	fmt.Println("  " + colorGreen + "go-gen-module" + colorReset + "       - Interactive module selector (generate new)")
	fmt.Println("  " + colorGreen + "go-update-module" + colorReset + "    - Update existing tests with new functions")
	fmt.Println("  " + colorGreen + "go-gen-update-all" + colorReset + "   - Check and update ALL modules")
	fmt.Println("  " + colorGreen + "go-gen-setup" + colorReset + "        - Alias for init")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  go-gen new my-api --module example.com/user/my-api")
	fmt.Println("  go-gen init [module-path]")
	fmt.Println("  go-gen go-gen-test-all")
	fmt.Println("  go-gen go-gen-module")
	fmt.Println("  go-gen go-update-module")
	fmt.Println("  go-gen go-gen-update-all")
	fmt.Println()
}

func newProject(args []string) {
	if len(args) != 1 && len(args) != 3 {
		fmt.Println(colorRed + "❌ Usage: go-gen new <project> [--module module-path]" + colorReset)
		os.Exit(1)
	}

	projectPath := args[0]
	modulePath := ""
	if len(args) == 3 {
		if args[1] != "--module" {
			fmt.Println(colorRed + "❌ Usage: go-gen new <project> [--module module-path]" + colorReset)
			os.Exit(1)
		}
		modulePath = strings.TrimSpace(args[2])
	}

	if info, err := os.Stat(projectPath); err == nil {
		if !info.IsDir() {
			fmt.Printf(colorRed+"❌ %s already exists and is not a directory\n"+colorReset, projectPath)
			os.Exit(1)
		}
		entries, err := os.ReadDir(projectPath)
		if err != nil {
			fmt.Printf(colorRed+"❌ Cannot inspect %s: %v\n"+colorReset, projectPath, err)
			os.Exit(1)
		}
		if len(entries) > 0 {
			fmt.Printf(colorRed+"❌ Directory %s is not empty\n"+colorReset, projectPath)
			fmt.Println("Choose a new directory or run 'go-gen init' inside an existing project.")
			os.Exit(1)
		}
	} else if !os.IsNotExist(err) {
		fmt.Printf(colorRed+"❌ Cannot inspect %s: %v\n"+colorReset, projectPath, err)
		os.Exit(1)
	} else if err := os.MkdirAll(projectPath, 0o755); err != nil {
		fmt.Printf(colorRed+"❌ Cannot create %s: %v\n"+colorReset, projectPath, err)
		os.Exit(1)
	}

	originalDir, err := os.Getwd()
	if err != nil {
		fmt.Printf(colorRed+"❌ Cannot determine current directory: %v\n"+colorReset, err)
		os.Exit(1)
	}
	defer os.Chdir(originalDir)

	if err := os.Chdir(projectPath); err != nil {
		fmt.Printf(colorRed+"❌ Cannot enter %s: %v\n"+colorReset, projectPath, err)
		os.Exit(1)
	}

	setupArgs := []string{}
	if modulePath != "" {
		setupArgs = append(setupArgs, modulePath)
	}
	setupModule(setupArgs)
	fmt.Printf("Enter your project first: cd %q\n", projectPath)
}

func generateAll() {
	fmt.Println(colorCyan + "\n🔍 Scanning for modules..." + colorReset)

	scanner := internal.NewScanner()
	modules, err := scanner.DetectModules()
	if err != nil {
		fmt.Printf(colorRed+"❌ Error scanning modules: %v\n"+colorReset, err)
		os.Exit(1)
	}

	if len(modules) == 0 {
		fmt.Println(colorYellow + "⚠️  No modules found in internal/controllers/" + colorReset)
		return
	}

	fmt.Printf(colorBlue+"📋 Found %d module(s): %s\n\n"+colorReset, len(modules), strings.Join(modules, ", "))

	generator := internal.NewGenerator()
	generated := 0
	skipped := 0

	for _, module := range modules {
		status := generator.CheckModuleStatus(module)

		if status.AllExist {
			fmt.Printf(colorYellow+"⏭️  Skipping %s (tests already exist)\n"+colorReset, module)
			skipped++
			continue
		}

		fmt.Printf(colorBlue+"📝 Generating tests for \"%s\"...\n"+colorReset, module)

		err := generator.GenerateModule(module)
		if err != nil {
			fmt.Printf(colorRed+"❌ Failed to generate %s: %v\n"+colorReset, module, err)
			continue
		}

		generated++
	}

	fmt.Println()
	fmt.Println(colorGreen + "╔════════════════════════════════════════════════════════╗" + colorReset)
	fmt.Printf(colorGreen+"║  ✅ Generated: %d module(s)                            ║\n"+colorReset, generated)
	fmt.Printf(colorYellow+"║  ⏭️  Skipped: %d module(s)                            ║\n"+colorReset, skipped)
	fmt.Println(colorGreen + "╚════════════════════════════════════════════════════════╝" + colorReset)
	fmt.Println()
	fmt.Println("Run tests with: go test ./tests/... -v")
	fmt.Println()
}

func generateModule() {
	fmt.Println(colorCyan + "\n🔍 Scanning for modules..." + colorReset)

	scanner := internal.NewScanner()
	modules, err := scanner.DetectModules()
	if err != nil {
		fmt.Printf(colorRed+"❌ Error scanning modules: %v\n"+colorReset, err)
		os.Exit(1)
	}

	if len(modules) == 0 {
		fmt.Println(colorYellow + "⚠️  No modules found in internal/controllers/" + colorReset)
		return
	}

	generator := internal.NewGenerator()

	fmt.Println(colorCyan + "\n📋 Available Modules:" + colorReset)
	fmt.Println()

	var moduleNames []string
	for _, module := range modules {
		status := generator.CheckModuleStatus(module)
		if status.AllExist {
			fmt.Printf("  • %-15s (✅ tests exist)\n", module)
		} else {
			fmt.Printf("  • %-15s (❌ tests missing)\n", module)
		}
		moduleNames = append(moduleNames, module)
	}
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter module name to generate tests (or 'cancel' to exit): ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(strings.ToLower(input))

	if input == "cancel" || input == "" {
		fmt.Println(colorYellow + "\n⚠️  Cancelled." + colorReset)
		return
	}

	// Validate module name
	var selectedModule string
	for _, module := range modules {
		if strings.ToLower(module) == input {
			selectedModule = module
			break
		}
	}

	if selectedModule == "" {
		fmt.Printf(colorRed+"\n❌ Invalid module name: '%s'\n"+colorReset, input)
		fmt.Println("Available modules: " + strings.Join(moduleNames, ", "))
		os.Exit(1)
	}

	fmt.Printf(colorBlue+"\n📝 Generating tests for \"%s\"...\n\n"+colorReset, selectedModule)

	err = generator.GenerateModule(selectedModule)
	if err != nil {
		fmt.Printf(colorRed+"❌ Failed to generate tests: %v\n"+colorReset, err)
		os.Exit(1)
	}

	fmt.Println()
	fmt.Println(colorGreen + "╔════════════════════════════════════════════════════════╗" + colorReset)
	fmt.Println(colorGreen + "║  ✅ Tests generated successfully!                      ║" + colorReset)
	fmt.Println(colorGreen + "╚════════════════════════════════════════════════════════╝" + colorReset)
	fmt.Println()
	fmt.Println("Run tests with: go test ./tests/... -v")
	fmt.Println()
}

func updateModule() {
	fmt.Println(colorCyan + "\n🔍 Scanning for modules..." + colorReset)

	scanner := internal.NewScanner()
	modules, err := scanner.DetectModules()
	if err != nil {
		fmt.Printf(colorRed+"❌ Error scanning modules: %v\n"+colorReset, err)
		os.Exit(1)
	}

	if len(modules) == 0 {
		fmt.Println(colorYellow + "⚠️  No modules found in internal/controllers/" + colorReset)
		return
	}

	fmt.Println(colorCyan + "\n📋 Available Modules:" + colorReset)
	fmt.Println()

	var moduleNames []string
	for _, module := range modules {
		fmt.Printf("  • %s\n", module)
		moduleNames = append(moduleNames, module)
	}
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter module name to update tests (or 'cancel' to exit): ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(strings.ToLower(input))

	if input == "cancel" || input == "" {
		fmt.Println(colorYellow + "\n⚠️  Cancelled." + colorReset)
		return
	}

	// Validate module name
	var selectedModule string
	for _, module := range modules {
		if strings.ToLower(module) == input {
			selectedModule = module
			break
		}
	}

	if selectedModule == "" {
		fmt.Printf(colorRed+"\n❌ Invalid module name: '%s'\n"+colorReset, input)
		fmt.Println("Available modules: " + strings.Join(moduleNames, ", "))
		os.Exit(1)
	}

	// Update the module
	updater := internal.NewUpdater()
	err = updater.UpdateModule(selectedModule)
	if err != nil {
		fmt.Printf(colorRed+"❌ Failed to update tests: %v\n"+colorReset, err)
		os.Exit(1)
	}

	fmt.Println()
	fmt.Println(colorGreen + "╔════════════════════════════════════════════════════════╗" + colorReset)
	fmt.Println(colorGreen + "║  ✅ Tests updated successfully!                        ║" + colorReset)
	fmt.Println(colorGreen + "╚════════════════════════════════════════════════════════╝" + colorReset)
	fmt.Println()
	fmt.Println("Run tests with: go test ./tests/... -v")
	fmt.Println()
}

func updateAll() {
	fmt.Println(colorCyan + "\n🔍 Scanning all modules for updates..." + colorReset)

	scanner := internal.NewScanner()
	modules, err := scanner.DetectModules()
	if err != nil {
		fmt.Printf(colorRed+"❌ Error scanning modules: %v\n"+colorReset, err)
		os.Exit(1)
	}

	if len(modules) == 0 {
		fmt.Println(colorYellow + "⚠️  No modules found in internal/controllers/" + colorReset)
		return
	}

	fmt.Printf(colorBlue+"\n📊 Found %d module(s) to check\n\n"+colorReset, len(modules))

	updater := internal.NewUpdater()

	for _, module := range modules {
		fmt.Printf(colorCyan+"📋 Module: %s\n"+colorReset, module)
		err = updater.UpdateModule(module)
		if err != nil {
			fmt.Printf(colorRed+"  ❌ Error checking %s: %v\n"+colorReset, module, err)
			continue
		}
		fmt.Println()
	}

	fmt.Println()
	fmt.Println(colorGreen + "╔════════════════════════════════════════════════════════╗" + colorReset)
	fmt.Printf(colorGreen+"║  📊 Total modules checked: %d\n"+colorReset, len(modules))
	fmt.Println(colorGreen + "╚════════════════════════════════════════════════════════╝" + colorReset)
	fmt.Println()
	fmt.Println("Run tests with: go test ./tests/... -v")
	fmt.Println()
}

func setupModule(args []string) {
	if len(args) > 1 {
		fmt.Println(colorRed + "❌ Usage: go-gen init [module-path]" + colorReset)
		os.Exit(1)
	}

	modulePath := ""
	if len(args) == 1 {
		modulePath = strings.TrimSpace(args[0])
	}

	fmt.Println(colorCyan + "\n🔧 Creating Go project structure..." + colorReset)

	result, err := internal.ScaffoldProject(".", modulePath)
	if err != nil {
		fmt.Printf(colorRed+"❌ Failed to initialize project: %v\n"+colorReset, err)
		os.Exit(1)
	}

	if result.CreatedGoMod {
		fmt.Printf(colorGreen+"✅ Created go.mod for module %s\n"+colorReset, result.ModulePath)
	} else {
		fmt.Printf(colorYellow+"⏭️  Using existing go.mod module %s\n"+colorReset, result.ModulePath)
	}

	for _, directory := range result.CreatedDirs {
		fmt.Printf(colorGreen+"✅ Created %s/\n"+colorReset, directory)
	}

	for _, file := range result.CreatedFiles {
		fmt.Printf(colorGreen+"✅ Created %s\n"+colorReset, file)
	}

	if containsString(result.CreatedFiles, "internal/controllers/example_controller.go") {
		if err := internal.NewGenerator().GenerateModule("example"); err != nil {
			fmt.Printf(colorRed+"❌ Failed to generate starter tests: %v\n"+colorReset, err)
			os.Exit(1)
		}
	}

	fmt.Println()
	fmt.Println(colorGreen + "╔════════════════════════════════════════════════════════╗" + colorReset)
	fmt.Println(colorGreen + "║  ✅ Project structure created!                         ║" + colorReset)
	fmt.Println(colorGreen + "╚════════════════════════════════════════════════════════╝" + colorReset)
	fmt.Println()
	fmt.Println("Next steps:")
	fmt.Println("  1. Run: go mod tidy")
	fmt.Println("  2. Run: go test ./...")
	fmt.Println("  3. Run: go run .")
	fmt.Println()
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func legacySetupModule() {
	fmt.Println(colorCyan + "\n🔧 Setting up go-gen for this project..." + colorReset)

	// Read go.mod to get module name
	goModPath := "go.mod"
	if _, err := os.Stat(goModPath); os.IsNotExist(err) {
		fmt.Printf(colorRed + "❌ go.mod not found in current directory\n" + colorReset)
		fmt.Println("Please run this command from your project root")
		os.Exit(1)
	}

	content, err := os.ReadFile(goModPath)
	if err != nil {
		fmt.Printf(colorRed+"❌ Error reading go.mod: %v\n"+colorReset, err)
		os.Exit(1)
	}

	lines := strings.Split(string(content), "\n")
	var moduleName string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			moduleName = strings.TrimSpace(strings.TrimPrefix(line, "module"))
			break
		}
	}

	if moduleName == "" {
		fmt.Printf(colorRed + "❌ Could not find module name in go.mod\n" + colorReset)
		os.Exit(1)
	}

	fmt.Printf(colorBlue+"📦 Detected module: %s\n"+colorReset, moduleName)

	// Update main.go with correct import
	mainFilePath := "cmd/go-gen/main.go"
	mainContent, err := os.ReadFile(mainFilePath)
	if err != nil {
		fmt.Printf(colorRed+"❌ Error reading %s: %v\n"+colorReset, mainFilePath, err)
		os.Exit(1)
	}

	oldImport := `"github.com/Phatthanaphone/go-structure/cmd/go-gen/internal"`
	newImport := fmt.Sprintf(`"%s/cmd/go-gen/internal"`, moduleName)

	updatedContent := strings.ReplaceAll(string(mainContent), oldImport, newImport)

	if string(mainContent) == updatedContent {
		fmt.Println(colorYellow + "⚠️  Import path already correct or not found" + colorReset)
	} else {
		err = os.WriteFile(mainFilePath, []byte(updatedContent), 0644)
		if err != nil {
			fmt.Printf(colorRed+"❌ Error writing %s: %v\n"+colorReset, mainFilePath, err)
			os.Exit(1)
		}
		fmt.Printf(colorGreen+"✅ Updated import path in %s\n"+colorReset, mainFilePath)
	}

	// Also update internal package files
	internalDir := "cmd/go-gen/internal"
	if _, err := os.Stat(internalDir); !os.IsNotExist(err) {
		entries, err := os.ReadDir(internalDir)
		if err == nil {
			for _, entry := range entries {
				if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".go") {
					filePath := filepath.Join(internalDir, entry.Name())
					content, err := os.ReadFile(filePath)
					if err == nil {
						updated := strings.ReplaceAll(string(content), oldImport, newImport)
						if string(content) != updated {
							os.WriteFile(filePath, []byte(updated), 0644)
						}
					}
				}
			}
		}
	}

	fmt.Println()
	fmt.Println(colorGreen + "╔════════════════════════════════════════════════════════╗" + colorReset)
	fmt.Println(colorGreen + "║  ✅ Setup complete!                                    ║" + colorReset)
	fmt.Println(colorGreen + "╚════════════════════════════════════════════════════════╝" + colorReset)
	fmt.Println()
	fmt.Println("You can now run: go run cmd/go-gen/main.go go-gen-module")
	fmt.Println()
}
