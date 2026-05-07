package emailtpl

import (
	"embed"
	"strings"
	"text/template"
)

type (
	TEXT = string
	HTML = string
)

//go:embed *.mjml
//go:embed *.txt
var FS embed.FS

func SetFS(fs embed.FS) {
	FS = fs
}

func parseTemplate(name string, data any) (string, error) {
	bytes, err := FS.ReadFile(name)
	if err != nil {
		return "", err
	}
	tmpl, err := template.New(name).Parse(string(bytes))
	if err != nil {
		return "", err
	}
	var out strings.Builder
	if err := tmpl.Execute(&out, data); err != nil {
		return "", err
	}
	return out.String(), nil
}
