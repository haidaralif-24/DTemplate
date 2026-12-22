package project

import (
	"dtemplate/internal/skills"
	"fmt"
	"path"
	"slices"
	"strings"
)

func DocIssues(p, s string) []string {
	var issues []string
	if strings.TrimSpace(s) == "" {
		return []string{"missing or empty " + p}
	}
	required := Sections[p]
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
			} else if l != "" {
				body = true
			}
			continue
		}
		if strings.HasPrefix(l, "```") || strings.HasPrefix(l, "~~~") {
			fence = l[:len(l)-len(strings.TrimLeft(l, l[:1]))]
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
	if strings.Contains(s, "TODO(dtemplate)") {
		issues = append(issues, p+": unfinished template")
	}
	return issues
}

func Docs(c Config) ([]string, error) {
	extra, ok := Profiles[c.Profile]
	if !ok || c.Format != 1 || Manifests[c.Language] == "" {
		return nil, fmt.Errorf("invalid format, profile or language; see dtemplate schema")
	}
	paths := Keys(Sections)
	for _, p := range append(slices.Clone(extra), c.Extra...) {
		if !Safe(p) || !strings.HasSuffix(p, ".md") {
			return nil, fmt.Errorf("invalid extra document %q", p)
		}
		if !slices.Contains(paths, p) {
			paths = append(paths, p)
		}
	}
	if err := skills.Validate(c.Skills); err != nil {
		return nil, err
	}
	return paths, collision(append(slices.Clone(paths), "dtemplate.json", Manifests[c.Language]))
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
				return fmt.Errorf("file blocks directory %s for %s", q, p)
			}
		}
	}
	return nil
}
