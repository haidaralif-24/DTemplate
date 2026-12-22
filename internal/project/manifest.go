package project

import (
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

type Project struct {
	Format   int            `json:"format"`
	Name     string         `json:"name"`
	Language string         `json:"language"`
	Deps     map[string]any `json:"dependencies"`
	Dev      map[string]any `json:"devDependencies"`
}

func Pretty(v any) string { b, _ := json.MarshalIndent(v, "", "  "); return string(b) + "\n" }

func goMajorMatches(module, version string) bool {
	major, _, _ := strings.Cut(version, ".")
	last := path.Base(module)
	if strings.HasPrefix(module, "gopkg.in/") {
		last = strings.TrimSuffix(last, "-unstable")
		dot := strings.LastIndexByte(last, '.')
		if dot < 0 || !Match(`v(0|[1-9][0-9]*)`, last[dot+1:]) {
			return false
		}
		suffix := last[dot+1:]
		// Go accepts old v0.0.0 pseudo-versions for .v1 paths.
		return suffix == major || suffix == "v1" && strings.HasPrefix(version, "v0.0.0-")
	}
	if Match(`v[0-9.]+`, last) {
		return Match(`v([2-9]|[1-9][0-9]+)`, last) && last == major
	}
	return major == "v0" || major == "v1"
}

func Manifest(m Project) (string, error) {
	return projectManifest(m, m.Name)
}

func ValidName(n string) bool {
	return len(n) <= 64 && Match("[a-z][a-z0-9]*(-[a-z0-9]+)*", n)
}

func projectManifest(m Project, goModule string) (string, error) {
	n, l := m.Name, m.Language
	if m.Format != 1 || !ValidName(n) || Manifests[l] == "" || m.Deps == nil || m.Dev == nil {
		return "", fmt.Errorf("invalid PROJECT header; use dtemplate example")
	}
	seen := map[string]bool{}
	var groups [2][]string
	for i, g := range []map[string]any{m.Deps, m.Dev} {
		for _, k := range Keys(g) {
			value := g[k]
			v, _ := value.(string)
			key := strings.ToLower(k)
			if l == "python" {
				key = regexp.MustCompile("[-_.]+").ReplaceAllString(key, "-")
			}
			if seen[key] {
				return "", fmt.Errorf("duplicate dependency %s", k)
			}
			seen[key] = true
			bad := fmt.Errorf("invalid %s dependency %q or version", l, k)
			ver := `[~^<>= ]*[0-9][0-9a-zA-Z.*+, ^~<>=|-]*`
			var row string
			switch l {
			case "rust":
				if !Match("[a-zA-Z0-9_][a-zA-Z0-9_-]*", k) {
					return "", bad
				}
				if obj, ok := value.(map[string]any); ok {
					v, _ = obj["version"].(string)
					fs, ok := obj["features"].([]any)
					if !ok || len(obj) != 2 {
						return "", bad
					}
					for _, x := range fs {
						s, _ := x.(string)
						if !Match("[a-zA-Z0-9_+.-]+", s) {
							return "", bad
						}
					}
					b, _ := json.Marshal(fs)
					row = fmt.Sprintf("%s = { version = %q, features = %s }", k, v, b)
				} else {
					row = fmt.Sprintf("%s = %q", k, v)
				}
				if !Match(ver, v) {
					return "", bad
				}
			case "python":
				if !Match("[a-zA-Z0-9]([a-zA-Z0-9_.-]*[a-zA-Z0-9])?", k) || !Match(`[<>=!~]{1,3}[0-9][a-zA-Z0-9.*+_-]*(, *[<>=!~]{1,3}[0-9][a-zA-Z0-9.*+_-]*)*`, v) {
					return "", bad
				}
				row = fmt.Sprintf("%q", k+v)
			case "go":
				if !Match(`[a-zA-Z0-9.-]+/[a-zA-Z0-9_./-]+`, k) || strings.Contains(k, "..") || strings.Contains(k, "//") || !Match(`v[0-9]+\.[0-9]+\.[0-9]+(-[a-zA-Z0-9.-]+)?`, v) {
					return "", bad
				}
				if !goMajorMatches(k, v) {
					return "", fmt.Errorf("Go dependency %q: version %q does not match the module path's major version", k, v)
				}
				row = k + " " + v
			default:
				if !Match(`(@[a-z0-9][a-z0-9_.-]*/)?[a-z0-9][a-z0-9_.-]*`, k) || !Match(ver, v) {
					return "", bad
				}
			}
			groups[i] = append(groups[i], row)
		}
	}
	a, b := groups[0], groups[1]
	switch l {
	case "rust":
		return fmt.Sprintf("[package]\nname = %q\nversion = \"0.1.0\"\nedition = \"2024\"\npublish = false\n\n[dependencies]\n%s\n\n[dev-dependencies]\n%s\n", n, strings.Join(a, "\n"), strings.Join(b, "\n")), nil
	case "python":
		return fmt.Sprintf("[project]\nname = %q\nversion = \"0.1.0\"\nrequires-python = \">=3.11\"\ndependencies = [%s]\n\n[project.optional-dependencies]\ndev = [%s]\n", n, strings.Join(a, ", "), strings.Join(b, ", ")), nil
	case "go":
		s := "module " + goModule + "\n\ngo 1.24.0\n"
		all := append(a, b...)
		slices.Sort(all)
		if len(all) > 0 {
			s += "\nrequire (\n\t" + strings.Join(all, "\n\t") + "\n)\n"
		}
		return s, nil
	}
	return Pretty(map[string]any{"name": n, "version": "0.1.0", "private": true, "type": "module", "dependencies": m.Deps, "devDependencies": m.Dev}), nil
}

func Render(m Project, profile string, f Files, hashes map[string]string, text string) (string, Files, error) {
	c := Config{Format: 1, Profile: profile, Language: m.Language, Skills: hashes}
	paths, e := Docs(c)
	if e != nil {
		return "", nil, e
	}
	var issues []string
	for _, p := range paths {
		issues = append(issues, DocIssues(p, f[p])...)
	}
	if len(issues) > 0 {
		return "", nil, fmt.Errorf("%s", strings.Join(issues, "\n"))
	}
	for _, p := range Keys(f) {
		first, _, _ := strings.Cut(p, "/")
		switch strings.ToLower(first) {
		case "cargo.toml", "go.mod", "go.sum", "package.json", "pyproject.toml", "dtemplate.json", "cargo.lock", "package-lock.json", "pnpm-lock.yaml", "yarn.lock", "uv.lock":
			return "", nil, fmt.Errorf("reserved root file %s", p)
		}
	}
	f[Manifests[m.Language]] = text
	f["dtemplate.json"] = Pretty(c)
	f[".gitignore"] = "target/\nnode_modules/\ndist/\n.venv/\n__pycache__/\n.env\n.env.*\n.DS_Store\n"
	return m.Name, f, collision(Keys(f))
}
