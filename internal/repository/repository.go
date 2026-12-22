package repository

import (
	"dtemplate/internal/project"
	"dtemplate/internal/skills"
	"fmt"
	"slices"
	"strings"
)

func Inspect(cmd, dir, profile, lang string) (map[string]any, error) {
	return inspect(cmd, dir, profile, lang, false, nil)
}

// PreviewInit runs the same preflight as init without opening files for writing.
func PreviewInit(dir, profile, lang string) (map[string]any, error) {
	return inspect("init", dir, profile, lang, true, nil)
}

func ApplyInit(dir, profile, lang string, expected []string) (map[string]any, error) {
	return inspect("init", dir, profile, lang, false, expected)
}

func inspect(cmd, dir, profile, lang string, preview bool, expected []string) (map[string]any, error) {
	if dir == "" {
		dir = "."
	}
	root, e := openDirectory(dir)
	if e != nil {
		return nil, e
	}
	defer root.Close()
	var c project.Config
	b, existing, e := readManaged(root, "dtemplate.json")
	if e != nil {
		return nil, e
	}
	if existing {
		if e = project.Strict(b, &c); e != nil {
			return nil, fmt.Errorf("dtemplate.json: %w", e)
		}
		if profile != "" && profile != c.Profile || lang != "" && lang != c.Language {
			return nil, fmt.Errorf("flags conflict with dtemplate.json")
		}
	} else {
		c = project.Config{Format: 1, Profile: profile, Language: lang}
		if c.Profile == "" {
			c.Profile = "base"
		}
	}
	if cmd == "skills" {
		if existing {
			if _, err := project.Docs(c); err != nil {
				return nil, err
			}
		}
		states, _, err := skills.Inventory(root, c.Skills)
		return map[string]any{"skills": states, "directory": dir}, err
	}
	if c.Language == "" && !existing {
		for _, l := range []string{"go", "rust", "python", "javascript"} {
			st, err := managed(root, project.Manifests[l])
			if err == nil && st == nil {
				continue
			}
			if err != nil {
				return nil, err
			}
			if !st.Mode().IsRegular() {
				continue
			}
			if c.Language != "" {
				return nil, fmt.Errorf("multiple manifests; specify --language")
			}
			c.Language = l
		}
		if c.Language == "" {
			return nil, fmt.Errorf("no recognized manifest file; specify --language")
		}
	}
	paths, e := project.Docs(c)
	if e != nil {
		return nil, e
	}
	type template struct{ path, body string }
	var pending []template
	issues := []string{}
	if cmd == "init" && !existing {
		pending = append(pending, template{"dtemplate.json", project.Pretty(c)})
	}
	for _, p := range paths {
		b, found, err := readManaged(root, p)
		if err != nil {
			return nil, err
		}
		if !found && cmd == "init" {
			body := "# " + strings.TrimSuffix(p, ".md") + "\n"
			for _, h := range project.Sections[p] {
				body += "\n## " + h + "\n\nTODO(dtemplate) Write the " + h + " section.\n"
			}
			if len(project.Sections[p]) == 0 {
				body += "\nTODO(dtemplate) Describe " + p + ".\n"
			}
			pending = append(pending, template{p, body})
			b = body
		}
		issues = append(issues, project.DocIssues(p, b)...)
	}
	p := project.Manifests[c.Language]
	st, err := managed(root, p)
	if err != nil {
		return nil, err
	}
	if st == nil || !st.Mode().IsRegular() || st.Size() == 0 {
		issues = append(issues, "missing or empty "+p)
	}
	if cmd == "sync" && !existing {
		issues = append(issues, "missing dtemplate.json (run dtemplate init)")
	}
	if c.Skills != nil {
		_, drift, err := skills.Inventory(root, c.Skills)
		if err != nil {
			return nil, err
		}
		issues = append(issues, drift...)
	}
	changes := []string{}
	for _, file := range pending {
		changes = append(changes, file.path)
	}
	if expected != nil && !slices.Equal(expected, changes) {
		return nil, fmt.Errorf("repository changed, preview again")
	}
	if !preview {
		for _, file := range pending {
			if e = writeNew(root, file.path, file.body); e != nil {
				return nil, e
			}
		}
	}
	return map[string]any{"config": c, "files_created": changes, "issues": issues, "directory": dir}, nil
}
