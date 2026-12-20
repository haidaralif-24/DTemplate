package main

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Files map[string]string

var sections = map[string][]string{
	"README.md": {"Overview", "Status", "Quick start", "Verification"},
	"SPEC.md":   {"Goal", "Scope", "Design", "Acceptance criteria"},
	"AGENTS.md": {"Workflow", "Boundaries", "Checks", "Handoff"}}
var profiles = map[string][]string{"base": {}, "systems": {"ARCHITECTURE.md", "BENCHMARKS.md"}, "web": {"ARCHITECTURE.md", "DEPLOYMENT.md"}, "ai": {"ARCHITECTURE.md", "EVALUATION.md", "DEPLOYMENT.md"}, "embedded": {"HARDWARE.md", "ARCHITECTURE.md", "BENCHMARKS.md"}, "research": {"METHODS.md", "SOURCES.md"}}
var manifests = Files{"rust": "Cargo.toml", "go": "go.mod", "python": "pyproject.toml", "typescript": "package.json", "javascript": "package.json"}

type Config struct {
	Format   int      `json:"format"`
	Profile  string   `json:"profile"`
	Language string   `json:"language"`
	Extra    []string `json:"extra,omitempty"`
}

func keys[M ~map[string]V, V any](m M) []string { return slices.Sorted(maps.Keys(m)) }
func match(pattern, s string) bool              { return regexp.MustCompile("^(" + pattern + ")$").MatchString(s) }
func safe(p string) bool {
	if len(p) > 512 {
		return false
	}
	for _, v := range strings.Split(p, "/") {
		if len(v) > 200 || !match(`[a-zA-Z0-9_][a-zA-Z0-9_.-]*`, v) || strings.HasSuffix(v, ".") {
			return false
		}
	}
	return true
}
func strict(s string, out any) error {
	d := json.NewDecoder(strings.NewReader(s))
	var walk func(int) error
	walk = func(depth int) error {
		if depth > 12 {
			return fmt.Errorf("JSON nested too deeply")
		}
		t, e := d.Token()
		if e != nil {
			return e
		}
		if t != json.Delim('{') && t != json.Delim('[') {
			return nil
		}
		seen := map[string]bool{}
		for d.More() {
			if t == json.Delim('{') {
				k, e := d.Token()
				if e != nil {
					return e
				}
				key := k.(string)
				if depth == 0 {
					// The decoder matches top-level struct fields case-insensitively.
					key = strings.Map(func(r rune) rune {
						for {
							next := unicode.SimpleFold(r)
							if next <= r {
								return next
							}
							r = next
						}
					}, key)
				}
				if seen[key] {
					return fmt.Errorf("duplicate key %q", k)
				}
				seen[key] = true
			}
			if e := walk(depth + 1); e != nil {
				return e
			}
		}
		_, e = d.Token()
		return e
	}
	if e := walk(0); e != nil {
		return e
	}
	if _, e := d.Token(); e != io.EOF {
		return fmt.Errorf("unexpected trailing JSON")
	}
	d = json.NewDecoder(strings.NewReader(s))
	d.DisallowUnknownFields()
	return d.Decode(out)
}
func parse(raw string) (Files, error) {
	if !utf8.ValidString(raw) || strings.ContainsRune(raw, 0) {
		return nil, fmt.Errorf("expected UTF-8 text")
	}
	lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(strings.TrimPrefix(raw, "\ufeff"), "\r\n", "\n")), "\n")
	if m := regexp.MustCompile("^(`{3,}|~{3,})(markdown|md|text)?$").FindStringSubmatch(lines[0]); m != nil {
		if len(lines) < 2 || lines[len(lines)-1] != m[1] {
			return nil, fmt.Errorf("unclosed outer fence")
		}
		lines = lines[1 : len(lines)-1]
	}
	files := Files{}
	seen := map[string]bool{}
	current := ""
	start := 0
	for i, l := range lines {
		switch {
		case strings.HasPrefix(l, "<Start ") && strings.HasSuffix(l, ">"):
			if current != "" {
				return nil, fmt.Errorf("line %d: missing <End> for %s", i+1, current)
			}
			current = l[7 : len(l)-1]
			start = i + 1
			if len(files) == 0 && current != "PROJECT" {
				return nil, fmt.Errorf("put <Start PROJECT> first")
			}
			k := strings.ToLower(current)
			if !safe(current) || seen[k] || len(files) >= 512 {
				return nil, fmt.Errorf("line %d: unsafe, repeated or excessive path %q", i+1, current)
			}
			seen[k] = true
		case l == "<End>":
			if current == "" {
				return nil, fmt.Errorf("line %d: unmatched <End>", i+1)
			}
			body := strings.Join(lines[start:i], "\n")
			if strings.TrimSpace(body) == "" {
				return nil, fmt.Errorf("empty %s", current)
			}
			files[current] = body + "\n"
			current = ""
		case current == "" && strings.TrimSpace(l) != "":
			return nil, fmt.Errorf("line %d: unexpected text outside block", i+1)
		}
	}
	if current != "" {
		return nil, fmt.Errorf("missing <End> for %s", current)
	}
	if files["PROJECT"] == "" {
		return nil, fmt.Errorf("missing PROJECT")
	}
	return files, nil
}
func docIssues(p, s string) []string {
	var issues []string
	if strings.TrimSpace(s) == "" {
		return []string{"missing or empty " + p}
	}
	required := sections[p]
	var found []string
	fence, heading := "", ""
	body := false
	finish := func() {
		if heading != "" && !body {
			issues = append(issues, p+": empty section "+heading)
		}
	}
	for _, line := range strings.Split(s, "\n") {
		l := strings.TrimSpace(line)
		if fence != "" {
			if strings.HasPrefix(l, fence) && strings.Trim(l, fence[:1]) == "" {
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(l, "```") || strings.HasPrefix(l, "~~~") {
			fence = l[:len(l)-len(strings.TrimLeft(l, l[:1]))]
			body = true
			continue
		}
		if strings.HasPrefix(line, "## ") {
			finish()
			heading = strings.TrimSpace(line[3:])
			body = false
			if slices.Contains(required, heading) {
				found = append(found, heading)
			}
		} else if l != "" && l != "..." && !strings.HasPrefix(l, "TODO") {
			body = true
		}
	}
	finish()
	if fence != "" {
		issues = append(issues, p+": unclosed Markdown fence")
	}
	if !slices.Equal(found, required) {
		issues = append(issues, p+": expected ## headings in order: "+strings.Join(required, ", "))
	}
	if strings.Contains(s, "TODO(darz)") {
		issues = append(issues, p+": unfinished template")
	}
	return issues
}
func docs(c Config) ([]string, error) {
	extra, ok := profiles[c.Profile]
	if !ok || c.Format != 1 || manifests[c.Language] == "" {
		return nil, fmt.Errorf("invalid format, profile or language; see darz schema")
	}
	paths := keys(sections)
	for _, p := range append(slices.Clone(extra), c.Extra...) {
		if !safe(p) || !strings.HasSuffix(p, ".md") {
			return nil, fmt.Errorf("invalid extra document %q", p)
		}
		if !slices.Contains(paths, p) {
			paths = append(paths, p)
		}
	}
	return paths, collision(paths)
}
func collision(paths []string) error {
	files := make(map[string]bool, len(paths))
	for _, p := range paths {
		files[p] = true
	}
	seen := map[string]string{}
	for _, p := range paths {
		for q := p; q != "."; q = path.Dir(q) {
			k := strings.ToLower(q)
			if prev, ok := seen[k]; ok && prev != q {
				return fmt.Errorf("case collision %s and %s", prev, q)
			}
			seen[k] = q
			if files[q] && q != p {
				return fmt.Errorf("file blocks directory %s", q)
			}
		}
	}
	return nil
}
