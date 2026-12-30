package internal

import (
	"bytes"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"
)

// GenerateCRUDModule adds a named CRUD module to a generated project.
func GenerateCRUDModule(name string) error {
	if !regexp.MustCompile(`^[a-z][a-z0-9]*$`).MatchString(name) {
		return fmt.Errorf("module name must be a lowercase Go identifier, such as product")
	}
	if _, err := os.Stat("go.mod"); err != nil {
		return fmt.Errorf("run this command from the project root with go.mod")
	}
	main, err := os.ReadFile("main.go")
	if err != nil {
		return fmt.Errorf("read main.go: %w", err)
	}
	source := string(main)
	install := "\troutes.Install(app, controllers.NewExampleController(service))"
	appInit := "\tapp := fiber.New("
	if !strings.Contains(source, install) || !strings.Contains(source, appInit) {
		return fmt.Errorf("main.go does not match the generated project wiring; add the module manually")
	}
	capital := capitalize(name)
	if strings.Contains(source, "New"+capital+"Controller") {
		return fmt.Errorf("module %s is already registered", name)
	}
	modulePath := getModuleName()
	files, err := completeStarterFiles()
	if err != nil {
		return err
	}
	replace := strings.NewReplacer("Examples", capitalize(pluralize(name)), "examples", pluralize(name), "Example", capital, "example", name)
	paths := []string{
		"internal/models/example.go",
		"internal/repositories/example_repository.go",
		"internal/services/example_service.go",
		"internal/controllers/example_controller.go",
		"internal/responses/example_response.go",
	}
	output := make(map[string][]byte)
	for _, path := range paths {
		content, ok := files[path]
		if !ok {
			return fmt.Errorf("missing starter template %s", path)
		}
		output[replace.Replace(path)] = []byte(strings.ReplaceAll(replace.Replace(content), starterModuleToken, modulePath))
	}
	output["internal/requests/"+name+"_request.go"] = []byte(fmt.Sprintf(`package requests
type Create%sRequest struct { Name string %cjson:"name"%c }
type Update%sRequest struct { Name string %cjson:"name"%c }
`, capital, 96, 96, capital, 96, 96))
	data := newTemplateData(name, true)
	for path, sourceTemplate := range map[string]string{
		"tests/unit/controllers/" + name + "_controller_test.go": controllerTestTemplate,
		"tests/unit/services/" + name + "_service_test.go":       serviceTestTemplate,
		"tests/integration/" + name + "_repository_test.go":      repositoryTestTemplate,
	} {
		tmpl, err := template.New(path).Parse(sourceTemplate)
		if err != nil {
			return err
		}
		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, data); err != nil {
			return err
		}
		output[path] = buf.Bytes()
	}
	source = strings.Replace(source, appInit, fmt.Sprintf("\tif err := db.AutoMigrate(&models.%s{}); err != nil { logger.Error(\"migration failed\", \"error\", err); return }\n%s", capital, appInit), 1)
	source = strings.Replace(source, install, install+fmt.Sprintf("\n\tcontrollers.New%sController(services.New%sService(repositories.New%sRepository(db))).RegisterRoutes(app)", capital, capital, capital), 1)
	if !strings.Contains(source, "\""+modulePath+"/internal/models\"") {
		source = strings.Replace(source, "import (", "import (\n\""+modulePath+"/internal/models\"", 1)
	}
	output["main.go"] = []byte(source)
	for path, content := range output {
		formatted, err := format.Source(content)
		if err != nil {
			return fmt.Errorf("format %s: %w", path, err)
		}
		output[path] = formatted
		if path != "main.go" {
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				return fmt.Errorf("cannot create %s: file exists or cannot be inspected", path)
			}
		}
	}
	for path, content := range output {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, content, 0o644); err != nil {
			return err
		}
		fmt.Println("Created or updated", path)
	}
	return nil
}
