package tests

import (
	"dtemplate/internal/project"
	"dtemplate/internal/repository"
	"dtemplate/internal/skills"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func skillHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, name := range skills.Names {
		dir := filepath.Join(home, ".codex", "skills", name)
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: "+name+"\ndescription: Test\n---\nTest body\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(home, ".codex", "skills", "verification-before-completion")
}

func TestSkillDrift(t *testing.T) {
	source := skillHome(t)
	files := project.Files{}
	expected, err := skills.Provision(files)
	if err != nil || len(files) != 3 || skills.Validate(expected) != nil {
		t.Fatalf("%v: %v", expected, err)
	}
	dir := t.TempDir()
	if err := repository.Create(filepath.Join(dir, "project"), files); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(filepath.Join(dir, "project"))
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := os.Remove(filepath.Join(source, "SKILL.md")); err != nil {
		t.Fatal(err)
	}
	check := func(status string, count int) {
		t.Helper()
		got, issues, err := skills.Inventory(root, expected)
		if err != nil || got["ponytail"] != status || len(issues) != count {
			t.Fatalf("%v, %v, %v", got, issues, err)
		}
	}
	check("present", 0)
	path := ".agents/skills/ponytail/SKILL.md"
	if err := root.WriteFile(path, []byte(files[path]+"extra\n"), 0600); err != nil {
		t.Fatal(err)
	}
	check("modified", 1)
	if err := root.WriteFile(path, []byte("---\nname: other\n---\nx"), 0600); err != nil {
		t.Fatal(err)
	}
	check("invalid", 1)
	if err := root.Remove(path); err != nil {
		t.Fatal(err)
	}
	check("missing", 1)
	if err := root.Symlink("../ponytail-review/SKILL.md", path); err != nil {
		t.Fatal(err)
	}
	check("invalid", 1)
	expected["ponytail"] = strings.Repeat("G", 64)
	if skills.Validate(expected) == nil {
		t.Fatal("accepted bad digest")
	}
	delete(expected, "ponytail")
	if skills.Validate(expected) == nil {
		t.Fatal("accepted partial inventory")
	}
}

func TestSkillPreflight(t *testing.T) {
	for _, tc := range []string{"missing", "extra", "wrong", "link", "ancestor", "duplicate"} {
		t.Run(tc, func(t *testing.T) {
			dir := skillHome(t)
			file := filepath.Join(dir, "SKILL.md")
			var err error
			switch tc {
			case "missing":
				err = os.Remove(file)
			case "extra":
				err = os.Mkdir(filepath.Join(dir, "scripts"), 0700)
			case "wrong":
				err = os.WriteFile(file, []byte("---\nname: another\n---\nx"), 0600)
			case "duplicate":
				err = os.WriteFile(file, []byte("---\nname: another\nname: verification-before-completion\n---\nx"), 0600)
			case "link", "ancestor":
				if tc == "ancestor" {
					file = filepath.Dir(dir)
				}
				dst := filepath.Join(t.TempDir(), "saved")
				if err = os.Rename(file, dst); err == nil {
					err = os.Symlink(dst, file)
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			f := project.Files{}
			if _, err := skills.Provision(f); err == nil || len(f) != 0 {
				t.Fatalf("preflight: %v, %v", f, err)
			}
		})
	}
}
