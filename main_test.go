package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	name, f, e := plan(example, "base")
	if e != nil {
		t.Fatal(e)
	}
	_, ff, e := plan("````markdown\n"+strings.ReplaceAll(example, "\n", "\r\n")+"````", "base")
	if e != nil || !reflect.DeepEqual(f, ff) {
		t.Fatal(e)
	}
	dir := filepath.Join(t.TempDir(), name)
	if e = create(dir, f); e != nil {
		t.Fatal(e)
	}
	if create(dir, f) == nil {
		t.Fatal("overwrote project")
	}
	r, e := repo("audit", dir, "", "")
	if e != nil || len(r["issues"].([]string)) != 0 {
		t.Fatal(e, r)
	}
}
func TestReject(t *testing.T) {
	for _, p := range []string{"../escape", "/abs", ".git/config", "a/../../b", "README.MD", "Cargo.toml", "README.md/sub", "darz.json", "a\\b"} {
		if _, _, e := plan(strings.Replace(example, "src/main.rs", p, 1), "base"); e == nil {
			t.Error(p)
		}
	}
	for _, s := range []string{example + "extra", strings.Replace(example, "<End>", "", 1), strings.Replace(example, "## Scope", "```\n## Scope\n```", 1), strings.Replace(example, `"format":1`, `"format":1,"format":1`, 1), strings.Replace(example, "## Overview", "## Status", 1)} {
		if _, _, e := plan(s, "base"); e == nil {
			t.Error("accepted invalid packet")
		}
	}
}
func TestProfiles(t *testing.T) {
	for p, docs := range profiles {
		s := example
		if p != "base" {
			if _, _, e := plan(s, p); e == nil {
				t.Fatal("missing docs", p)
			}
		}
		for _, d := range docs {
			s += "<Start " + d + ">\nProject notes\n<End>\n"
		}
		if _, _, e := plan(s, p); e != nil {
			t.Fatal(p, e)
		}
	}
}
func TestLanguages(t *testing.T) {
	for _, v := range [][3]string{{"go", "example.org/lib", "v1.0.0"}, {"python", "pytest", ">=8"}, {"javascript", "lib", "^1"}, {"typescript", "@types/node", "22"}, {"rust", "serde", "1"}} {
		m := Project{1, "demo", v[0], map[string]any{v[1]: v[2]}, map[string]any{}}
		s, e := manifest(m)
		if e != nil || !strings.Contains(s, v[1]) || !strings.Contains(s, v[2]) {
			t.Fatal(v, e, s)
		}
		m.Deps[v[1]] = "file:../other"
		if _, e = manifest(m); e == nil {
			t.Error(v)
		}
	}
}
func TestInit(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "README.md")
	if e := os.WriteFile(p, []byte("mine"), 0600); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 2; i++ {
		r, e := repo("init", d, "web", "go")
		if e != nil || len(r["issues"].([]string)) == 0 || i == 1 && len(r["files_created"].([]string)) != 0 {
			t.Fatal(e, r)
		}
	}
	if b, _ := os.ReadFile(p); string(b) != "mine" {
		t.Fatal("overwritten")
	}
}

func TestCLIExitStatusUsesCommand(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "darz")
	if output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build darz: %v\n%s", err, output)
	}
	repoDir := filepath.Join(dir, "audit")
	if err := os.Mkdir(repoDir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		command string
		exit    int
	}{{"init", 0}, {"audit", 1}} {
		t.Run(test.command, func(t *testing.T) {
			cmd := exec.Command(binary, "--json", test.command, "audit", "--language", "go")
			cmd.Dir = dir
			output, err := cmd.Output()
			code := 0
			if err != nil {
				var exitErr *exec.ExitError
				if !errors.As(err, &exitErr) {
					t.Fatal(err)
				}
				code = exitErr.ExitCode()
			}
			var result struct {
				Success bool
				Issues  []string
			}
			if err := json.Unmarshal(output, &result); err != nil {
				t.Fatalf("read JSON result: %v\n%s", err, output)
			}
			if code != test.exit || result.Success != (test.exit == 0) || len(result.Issues) == 0 {
				t.Fatalf("%s: exit %d, want %d with pending issues\n%s", test.command, code, test.exit, output)
			}
		})
	}
}

func TestRejectDuplicateJSONFieldsWithDifferentCase(t *testing.T) {
	for _, field := range []string{"Format", `\u0046ORMAT`} {
		packet := strings.Replace(example, `"format":1`, `"format":2,"`+field+`":1`, 1)
		_, _, err := plan(packet, "base")
		if err == nil || !strings.Contains(err.Error(), "duplicate key") {
			t.Errorf("format and %s: want duplicate key error, got %v", field, err)
		}
	}
	dir := t.TempDir()
	config := `{"format":1,"profile":"systems","Profile":"base","language":"go"}`
	if err := os.WriteFile(filepath.Join(dir, "darz.json"), []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := repo("audit", dir, "", ""); err == nil || !strings.Contains(err.Error(), "duplicate key") {
		t.Errorf("profile and Profile: want duplicate key error, got %v", err)
	}
}

func TestGoDependencyMajorVersion(t *testing.T) {
	for _, test := range []struct {
		path, version string
		valid         bool
	}{
		{"example.com/lib", "v2.0.0", false},
		{"example.com/lib/v2", "v3.0.0", false},
		{"example.com/lib/v1", "v1.0.0", false},
		{"example.com/lib/v02", "v2.0.0", false},
		{"example.com/lib/v2.0", "v2.0.0", false},
		{"example.com/lib", "v1.0.0", true},
		{"example.com/lib/v2", "v2.0.0-rc.1", true},
		{"gopkg.in/yaml.v2", "v2.4.0", true},
		{"gopkg.in/yaml.v2", "v1.0.0", false},
		{"gopkg.in/yaml", "v1.0.0", false},
		{"gopkg.in/check.v1", "v0.0.0-20161208181325-20d25e280405", true},
	} {
		t.Run(test.path+"@"+test.version, func(t *testing.T) {
			project := Project{1, "demo", "go", map[string]any{test.path: test.version}, map[string]any{}}
			got, err := manifest(project)
			if test.valid {
				if err != nil || !strings.Contains(got, test.path+" "+test.version+"\n") {
					t.Fatalf("want Go dependency, got %q, %v", got, err)
				}
			} else if err == nil {
				t.Fatalf("want module path and version to be rejected, got %q", got)
			}
		})
	}
}
