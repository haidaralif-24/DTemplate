package project

import (
	"dtemplate/assets"
	"dtemplate/internal/skills"
	"fmt"
	"slices"
)

var starters = map[string]struct {
	entry, tools, run string
}{
	"go":         {"main.go", "Go 1.24+", "go run ."},
	"rust":       {"src/main.rs", "Rust 1.85+ with Cargo", "cargo run --offline --quiet"},
	"python":     {"main.py", "Python 3.11+", "python3 main.py"},
	"javascript": {"main.js", "Node.js 24+ and pnpm", "pnpm exec node main.js"},
	"typescript": {"main.ts", "Node.js 24+ (native type stripping, no type checking) and pnpm", "pnpm exec node main.ts"},
}

// starter supplies only local source and documentation. The caller validates
// the project name, language and profile and renders the shared manifest.
func starter(name, language, profile string) Files {
	s := starters[language]
	greeting := "Hello, " + name + "!"
	files := Files{
		s.entry:        fmt.Sprintf(assets.Template("languages/"+language+"/"+s.entry), greeting),
		"README.md":    fmt.Sprintf(assets.Template("documents/README.md"), name, profile, s.tools, s.run, s.run, greeting),
		"SPEC.md":      fmt.Sprintf(assets.Template("documents/SPEC.md"), name, s.entry, greeting),
		"PLAN.md":      assets.Template("documents/PLAN.md"),
		"CHANGELOG.md": assets.Template("documents/CHANGELOG.md"),
		"AGENTS.md":    assets.Template("documents/AGENTS.md"),
	}
	for _, p := range Profiles[profile] {
		files[p] = assets.Template("profiles/" + p)
	}
	return files
}

func Scaffold(name, language, profile string, withSkills bool) (string, Files, error) {
	if language == "rust" && slices.Contains([]string{"build", "deps", "examples", "incremental"}, name) {
		return "", nil, fmt.Errorf("%s is reserved by Cargo, choose another project name", name)
	}
	m := Project{1, name, language, map[string]any{}, map[string]any{}}
	// A bare Go module name can shadow standard library imports.
	text, err := projectManifest(m, "example.com/"+name)
	if err != nil {
		return "", nil, fmt.Errorf("use a lowercase kebab-case project name starting with a letter (max 64 characters)")
	}
	f := starter(name, language, profile)
	var hashes map[string]string
	if withSkills {
		hashes, err = skills.Provision(f)
		if err != nil {
			return "", nil, err
		}
	}
	return Render(m, profile, f, hashes, text)
}
