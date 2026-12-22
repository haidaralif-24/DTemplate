package repository

import (
	"dtemplate/internal/project"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestInit(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "README.md")
	if e := os.WriteFile(p, []byte("mine"), 0600); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 2; i++ {
		r, e := Inspect("init", d, "web", "go")
		if e != nil || len(r["issues"].([]string)) == 0 || i == 1 && len(r["files_created"].([]string)) != 0 {
			t.Fatal(e, r)
		}
	}
	config, err := os.ReadFile(filepath.Join(d, "dtemplate.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(config) != project.Pretty(project.Config{Format: 1, Profile: "web", Language: "go"}) {
		t.Fatalf("unexpected web config: %s", config)
	}
	if b, _ := os.ReadFile(p); string(b) != "mine" {
		t.Fatal("overwritten")
	}
}

func TestRepoLanguageInference(t *testing.T) {
	dir := t.TempDir()
	for _, candidate := range []string{"", "go.mod"} {
		if candidate != "" {
			if err := os.Mkdir(filepath.Join(dir, candidate), 0755); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := Inspect("audit", dir, "", ""); err == nil || !strings.Contains(err.Error(), "--language") {
			t.Errorf("infer language with candidate %q: want guidance to use --language, got %v", candidate, err)
		}
	}
	if err := os.Remove(filepath.Join(dir, "go.mod")); err != nil {
		t.Fatal(err)
	}
	result, err := Inspect("audit", dir, "", "go")
	if err != nil || !slices.Contains(result["issues"].([]string), "missing or empty go.mod") {
		t.Fatalf("explicit Go language with missing manifest: got %v, %v", result, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte("{}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	result, err = Inspect("audit", dir, "", "")
	if err != nil || result["config"].(project.Config).Language != "javascript" {
		t.Fatalf("infer JavaScript from package.json: got %v, %v", result, err)
	}
	if err := os.Symlink("go.mod", filepath.Join(dir, "go.mod")); err != nil {
		t.Fatal(err)
	}
	if _, err := Inspect("audit", dir, "", ""); err == nil || !strings.Contains(err.Error(), "go.mod") {
		t.Errorf("infer language with a stat error: want error naming go.mod, got %v", err)
	}
	if err := os.Remove(filepath.Join(dir, "go.mod")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module demo\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Inspect("audit", dir, "", ""); err == nil || !strings.Contains(err.Error(), "--language") {
		t.Errorf("infer language with two manifests: want guidance to use --language, got %v", err)
	}
	result, err = Inspect("audit", dir, "", "typescript")
	if err != nil || result["config"].(project.Config).Language != "typescript" {
		t.Errorf("explicit TypeScript language: got %v, %v", result, err)
	}
}

func TestInitRejectsConflictingExtraPathsBeforeWriting(t *testing.T) {
	for _, test := range []struct {
		name    string
		extra   []string
		wantErr string
	}{
		{"file blocks directory", []string{"docs.md", "docs.md/nested.md"}, "file blocks directory"},
		{"case collision", []string{"README.md", "Readme.md"}, "case collision"},
		{"existing file blocks directory", []string{"dtemplate.json/custom.md"}, "dtemplate.json/custom.md"},
		{"exact duplicate", []string{"README.md"}, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			config := project.Pretty(project.Config{Format: 1, Profile: "base", Language: "go", Extra: test.extra})
			if err := os.WriteFile(filepath.Join(dir, "dtemplate.json"), []byte(config), 0600); err != nil {
				t.Fatal(err)
			}
			result, err := Inspect("init", dir, "", "")
			if test.wantErr == "" {
				want := []string{"AGENTS.md", "CHANGELOG.md", "PLAN.md", "README.md", "SPEC.md"}
				if err != nil || !slices.Equal(result["files_created"].([]string), want) {
					t.Fatalf("want one template per document, got %v, %v", result, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.wantErr) {
				t.Errorf("want %q, got %v", test.wantErr, err)
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(filepath.Join(dir, "dtemplate.json"))
			if err != nil || string(got) != config || len(entries) != 1 {
				t.Errorf("repository changed despite invalid config: %v, config %q, error %v", entries, got, err)
			}
		})
	}
}
