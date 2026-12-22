package skills

import (
	"crypto/sha256"
	"dtemplate/internal/textfile"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"
)

var hashPattern = regexp.MustCompile("^[0-9a-f]{64}$")
var Names = []string{"ponytail", "ponytail-review", "verification-before-completion"}

const Directory = ".agents/skills/"

func Validate(expected map[string]string) error {
	if expected == nil {
		return nil
	}
	if len(expected) != len(Names) {
		return fmt.Errorf("dtemplate.json: skills must include exactly %s", strings.Join(Names, ", "))
	}
	for _, name := range Names {
		if !hashPattern.MatchString(expected[name]) {
			return fmt.Errorf("dtemplate.json: missing or invalid SHA-256 for %s", name)
		}
	}
	return nil
}

// Accept a plain or quoted top-level name without interpreting other YAML.
func skillHeader(text, name string) bool {
	if !utf8.ValidString(text) || strings.ContainsRune(text, 0) {
		return false
	}
	rest, ok := strings.CutPrefix(strings.ReplaceAll(text, "\r\n", "\n"), "---\n")
	if !ok || strings.HasPrefix(rest, "---\n") {
		return false
	}
	header, body, ok := strings.Cut(rest, "\n---\n")
	if !ok || strings.TrimSpace(body) == "" {
		return false
	}
	found := false
	for line := range strings.SplitSeq(header, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok || strings.TrimRight(key, " \t") != "name" {
			continue
		}
		value = strings.TrimSpace(value)
		if found || value != name && value != "'"+name+"'" && value != "\""+name+"\"" {
			return false
		}
		found = true
	}
	return found
}

var errSkill = errors.New("expected one regular SKILL.md with matching name frontmatter and a body")

func readSkill(root *os.Root, base, name string) (string, error) {
	dir := base + name
	path := ""
	for part := range strings.SplitSeq(dir, "/") {
		path += part
		st, err := root.Lstat(path)
		if err != nil {
			return "", err
		}
		if !st.IsDir() {
			return "", errSkill
		}
		path += "/"
	}
	entries, err := fs.ReadDir(root.FS(), dir)
	if err != nil {
		return "", err
	}
	if len(entries) == 0 {
		return "", fs.ErrNotExist
	}
	if len(entries) != 1 || entries[0].Name() != "SKILL.md" || !entries[0].Type().IsRegular() {
		return "", errSkill
	}
	st, err := entries[0].Info()
	if err != nil {
		return "", err
	}
	if st.Size() > 8<<20 {
		return "", errSkill
	}
	f, err := root.Open(path + "SKILL.md")
	if err != nil {
		return "", err
	}
	defer f.Close()
	text, err := textfile.Read(f)
	if err != nil {
		return "", err
	}
	if !skillHeader(text, name) {
		return "", errSkill
	}
	return text, nil
}

func digest(text string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(text))) }

func Provision(f map[string]string) (map[string]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	st, err := os.Lstat(home)
	if err != nil {
		return nil, err
	}
	if !st.IsDir() {
		return nil, fmt.Errorf("expected a real home directory: %s", home)
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	copies := map[string]string{}
	expected := map[string]string{}
	for _, name := range Names {
		text, err := readSkill(root, ".codex/skills/", name)
		if err != nil {
			return nil, fmt.Errorf("~/.codex/skills/%s: %w (or omit --with-skills)", name, err)
		}
		copies[Directory+name+"/SKILL.md"] = text
		expected[name] = digest(text)
	}
	maps.Copy(f, copies)
	return expected, nil
}

func Inventory(root *os.Root, expected map[string]string) (map[string]string, []string, error) {
	status := map[string]string{}
	var issues []string
	for _, name := range Names {
		text, err := readSkill(root, Directory, name)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			status[name] = "missing"
		case errors.Is(err, errSkill):
			status[name] = "invalid"
		case err != nil:
			return nil, nil, err
		case expected != nil && digest(text) != expected[name]:
			status[name] = "modified"
		default:
			status[name] = "present"
		}
		if expected != nil && status[name] != "present" {
			issues = append(issues, Directory+name+"/SKILL.md: "+status[name]+" skill")
		}
	}
	return status, issues, nil
}
