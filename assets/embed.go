package assets

import "embed"

//go:embed prompts/seed.md
var Prompt string

//go:embed examples/hello.md
var Example string

//go:embed templates
var templates embed.FS

func Template(name string) string {
	data, err := templates.ReadFile("templates/" + name + ".tmpl")
	if err != nil {
		panic(err)
	}
	return string(data)
}
