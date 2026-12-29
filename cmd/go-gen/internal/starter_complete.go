package internal

import (
	"embed"
	"io/fs"
	"strings"
)

//go:embed all:starter_templates
var completeTemplates embed.FS

func completeStarterFiles() (map[string]string, error) {
	files := make(map[string]string)
	err := fs.WalkDir(completeTemplates, "starter_templates", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		content, err := completeTemplates.ReadFile(path)
		if err != nil {
			return err
		}
		name := strings.TrimSuffix(strings.TrimPrefix(path, "starter_templates/"), ".tmpl")
		files[name] = string(content)
		return nil
	})
	return files, err
}
