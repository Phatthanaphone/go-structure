package internal

import (
	"bytes"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"text/template"
)

func TestModelUsesUUID(t *testing.T) {
	for _, tc := range []struct {
		name string
		id   string
		want bool
	}{
		{"UUID", "uuid.UUID", true},
		{"numeric", "uint", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "example.go")
			source := "package models\ntype Example struct { ID " + tc.id + " }\n"
			if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
				t.Fatal(err)
			}
			if got := modelUsesUUID(path, "Example"); got != tc.want {
				t.Fatalf("modelUsesUUID() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestGeneratedTestTemplatesMatchIDType(t *testing.T) {
	for _, usesUUID := range []bool{false, true} {
		data := newTemplateData("example", usesUUID)
		for _, tc := range []struct {
			name   string
			source string
		}{
			{"controller", controllerTestTemplate},
			{"service", serviceTestTemplate},
			{"repository", repositoryTestTemplate},
		} {
			t.Run(tc.name+"/uuid="+map[bool]string{false: "false", true: "true"}[usesUUID], func(t *testing.T) {
				tmpl, err := template.New(tc.name).Parse(tc.source)
				if err != nil {
					t.Fatal(err)
				}
				var rendered bytes.Buffer
				if err := tmpl.Execute(&rendered, data); err != nil {
					t.Fatal(err)
				}
				if _, err := parser.ParseFile(token.NewFileSet(), "generated.go", rendered.Bytes(), 0); err != nil {
					t.Fatalf("generated Go is invalid: %v", err)
				}
				got := rendered.String()
				if usesUUID && strings.Contains(got, "id uint") {
					t.Fatal("UUID template contains numeric ID")
				}
				if !usesUUID && strings.Contains(got, "uuid.") {
					t.Fatal("numeric template contains UUID reference")
				}
			})
		}
	}
}
