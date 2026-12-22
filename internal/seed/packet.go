package seed

import (
	"dtemplate/assets"
	"dtemplate/internal/project"
	"dtemplate/internal/textfile"
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"
)

func parse(raw string) (project.Files, error) {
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
	files := project.Files{}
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
			if !project.Safe(current) || seen[k] || len(files) >= 512 {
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

func Plan(raw, profile string) (string, project.Files, error) {
	f, e := parse(raw)
	if e != nil {
		return "", nil, e
	}
	var m project.Project
	if e = project.Strict(f["PROJECT"], &m); e != nil {
		return "", nil, e
	}
	delete(f, "PROJECT")
	text, e := project.Manifest(m)
	if e != nil {
		return "", nil, e
	}
	return project.Render(m, profile, f, nil, text)
}

func ReadFile(p string) (string, error) {
	st, err := os.Lstat(p)
	if err != nil {
		return "", err
	}
	if !st.Mode().IsRegular() {
		return "", fmt.Errorf("expected regular packet file %s or - for stdin", p)
	}
	f, e := os.Open(p)
	if e != nil {
		return "", e
	}
	defer f.Close()
	return textfile.Read(f)
}

func Prompt(profile string) string {
	text := assets.Prompt
	if profile != "base" {
		text = strings.Replace(text, "Project brief:", "Also include separate blocks for "+strings.Join(project.Profiles[profile], ", ")+".\n\nProject brief:", 1)
	}
	return text
}
