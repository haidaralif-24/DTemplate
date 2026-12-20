package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestReadPacketSizeLimit(t *testing.T) {
	const limit = 8 << 20
	packet := strings.Repeat("x", limit)
	if got, err := read(strings.NewReader(packet)); err != nil || got != packet {
		t.Fatalf("read at limit: %d bytes, error %v", len(got), err)
	}
	if got, err := read(strings.NewReader(packet + "x")); err == nil || err.Error() != "input exceeds 8 MiB" || got != "" {
		t.Fatalf("read above limit: %d bytes, error %v", len(got), err)
	}
}

func TestReadCommandPacketSizeLimit(t *testing.T) {
	const limit = 8 << 20
	for _, mode := range []string{"exact", "excess", "failure"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestPacketProducer$", "--", mode)
			got, err := readCommand(cmd)
			if ctx.Err() != nil {
				t.Fatal("reader waited for the producer to finish")
			}
			if cmd.ProcessState == nil {
				t.Fatal("reader did not wait for the producer")
			}
			switch mode {
			case "exact":
				if err != nil || got != strings.Repeat("x", limit) {
					t.Fatalf("read at limit: %d bytes, error %v", len(got), err)
				}
			case "excess":
				if err == nil || err.Error() != "input exceeds 8 MiB" || got != "" {
					t.Fatalf("read above limit: %d bytes, error %v", len(got), err)
				}
			case "failure":
				var exitErr *exec.ExitError
				if !errors.As(err, &exitErr) || exitErr.ExitCode() != 7 || got != "" {
					t.Fatalf("read from failed producer: %d bytes, error %v", len(got), err)
				}
			}
		})
	}
}

func TestPacketProducer(t *testing.T) {
	if !slices.Contains(os.Args, "--") {
		return
	}
	mode := os.Args[len(os.Args)-1]
	if mode == "failure" {
		_, _ = os.Stdout.WriteString("packet")
		os.Exit(7)
	}
	chunk := strings.Repeat("x", 32<<10)
	for i := 0; mode == "excess" || i < 256; i++ {
		if _, err := os.Stdout.WriteString(chunk); err != nil {
			os.Exit(3)
		}
		if mode == "excess" {
			// Keep producing beyond the limit without accumulating a large fixture.
			time.Sleep(time.Millisecond)
		}
	}
	os.Exit(0)
}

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

func TestRepoLanguageInference(t *testing.T) {
	dir := t.TempDir()
	for _, candidate := range []string{"", "go.mod"} {
		if candidate != "" {
			if err := os.Mkdir(filepath.Join(dir, candidate), 0755); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := repo("audit", dir, "", ""); err == nil || !strings.Contains(err.Error(), "--language") {
			t.Errorf("infer language with candidate %q: want guidance to use --language, got %v", candidate, err)
		}
	}
	if err := os.Remove(filepath.Join(dir, "go.mod")); err != nil {
		t.Fatal(err)
	}
	result, err := repo("audit", dir, "", "go")
	if err != nil || !slices.Contains(result["issues"].([]string), "missing or empty go.mod") {
		t.Fatalf("explicit Go language with missing manifest: got %v, %v", result, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte("{}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	result, err = repo("audit", dir, "", "")
	if err != nil || result["config"].(Config).Language != "javascript" {
		t.Fatalf("infer JavaScript from package.json: got %v, %v", result, err)
	}
	if err := os.Symlink("go.mod", filepath.Join(dir, "go.mod")); err != nil {
		t.Fatal(err)
	}
	if _, err := repo("audit", dir, "", ""); err == nil || !strings.Contains(err.Error(), "go.mod") {
		t.Errorf("infer language with a stat error: want error naming go.mod, got %v", err)
	}
	if err := os.Remove(filepath.Join(dir, "go.mod")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module demo\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := repo("audit", dir, "", ""); err == nil || !strings.Contains(err.Error(), "--language") {
		t.Errorf("infer language with two manifests: want guidance to use --language, got %v", err)
	}
	result, err = repo("audit", dir, "", "typescript")
	if err != nil || result["config"].(Config).Language != "typescript" {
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
		{"existing file blocks directory", []string{"darz.json/custom.md"}, "darz.json/custom.md"},
		{"exact duplicate", []string{"README.md"}, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			config := pretty(Config{1, "base", "go", test.extra})
			if err := os.WriteFile(filepath.Join(dir, "darz.json"), []byte(config), 0600); err != nil {
				t.Fatal(err)
			}
			result, err := repo("init", dir, "", "")
			if test.wantErr == "" {
				want := []string{"AGENTS.md", "README.md", "SPEC.md"}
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
			got, err := os.ReadFile(filepath.Join(dir, "darz.json"))
			if err != nil || string(got) != config || len(entries) != 1 {
				t.Errorf("repository changed despite invalid config: %v, config %q, error %v", entries, got, err)
			}
		})
	}
}

func buildTestCLI(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "darz")
	if output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build darz: %v\n%s", err, output)
	}
	return binary
}

type cliTestResult struct {
	Success   *bool
	Created   bool
	Directory string
	Manifest  string
	Error     string
	Issues    []string
}

func runTestCLI(t *testing.T, binary, dir, input string, wantExit int, args ...string) cliTestResult {
	t.Helper()
	cmd := exec.Command(binary, append([]string{"--json"}, args...)...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(input)
	output, err := cmd.Output()
	code := 0
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatal(err)
		}
		code = exitErr.ExitCode()
	}
	var result cliTestResult
	if err := json.Unmarshal(output, &result); err != nil {
		t.Fatalf("%v: read JSON result: %v\n%s", args, err, output)
	}
	if code != wantExit || result.Success == nil || *result.Success != (wantExit == 0) {
		t.Fatalf("%v: exit %d, want %d with matching success field\n%s", args, code, wantExit, output)
	}
	return result
}

func readTestFile(t *testing.T, name string) []byte {
	t.Helper()
	content, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func TestCLIExitStatusUsesCommand(t *testing.T) {
	binary := buildTestCLI(t)
	dir := t.TempDir()
	repoDir := filepath.Join(dir, "audit")
	if err := os.Mkdir(repoDir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		command string
		exit    int
	}{{"init", 0}, {"audit", 1}} {
		t.Run(test.command, func(t *testing.T) {
			result := runTestCLI(t, binary, dir, "", test.exit, test.command, "audit", "--language", "go")
			if !slices.Contains(result.Issues, "AGENTS.md: unfinished template") {
				t.Fatalf("%s: missing unfinished template finding in %v", test.command, result.Issues)
			}
		})
	}
}

func TestCLIPacketLifecycle(t *testing.T) {
	binary := buildTestCLI(t)
	dir := t.TempDir()
	packet, err := exec.Command(binary, "example").Output()
	if err != nil {
		t.Fatal(err)
	}
	packetPath := filepath.Join(dir, "packet.md")
	if err := os.WriteFile(packetPath, packet, 0600); err != nil {
		t.Fatal(err)
	}
	piped := runTestCLI(t, binary, dir, string(packet), 0, "check", "-")
	fromFile := runTestCLI(t, binary, dir, "", 0, "check", packetPath)
	if piped.Created || fromFile.Created || piped.Directory != "hello-relay" || fromFile.Directory != piped.Directory ||
		!strings.Contains(piped.Manifest, `serde_json = "1"`) || fromFile.Manifest != piped.Manifest {
		t.Fatalf("unexpected previews: stdin %+v, file %+v", piped, fromFile)
	}
	if _, err := os.Stat(filepath.Join(dir, "hello-relay")); !os.IsNotExist(err) {
		t.Fatalf("check wrote to the destination or returned an unexpected error: %v", err)
	}

	var plainFiles map[string]string
	for _, input := range []string{string(packet), "````markdown\n" + string(packet) + "````\n"} {
		parent := t.TempDir()
		dest := filepath.Join(parent, "hello-relay")
		created := runTestCLI(t, binary, dir, input, 0, "new", "-", "--into", parent)
		if !created.Created || created.Directory != dest {
			t.Fatalf("unexpected creation result: %+v", created)
		}
		if audit := runTestCLI(t, binary, dir, "", 0, "audit", dest); len(audit.Issues) != 0 {
			t.Fatalf("generated example has audit findings: %v", audit.Issues)
		}
		runTestCLI(t, binary, dir, input, 2, "new", "-", "--into", parent)
		files := map[string]string{}
		err := filepath.WalkDir(dest, func(p string, entry os.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			relative, err := filepath.Rel(dest, p)
			if err != nil {
				return err
			}
			files[relative] = string(readTestFile(t, p))
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if plainFiles == nil {
			plainFiles = files
		} else if !reflect.DeepEqual(plainFiles, files) {
			t.Fatal("plain and fenced packets generated different files")
		}
	}

	parent := t.TempDir()
	bad := strings.Replace(string(packet), "<Start src/main.rs>", "<Start ../escape>", 1)
	rejected := runTestCLI(t, binary, dir, bad, 2, "new", "-", "--into", parent)
	if !strings.Contains(rejected.Error, "unsafe") {
		t.Fatalf("want unsafe path error, got %+v", rejected)
	}
	if entries, err := os.ReadDir(parent); err != nil || len(entries) != 0 {
		t.Fatalf("malformed packet left files in the destination: %v, %v", entries, err)
	}
}

func TestCLILanguageManifests(t *testing.T) {
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOSUMDB", "off")
	t.Setenv("GOWORK", "off")
	binary := buildTestCLI(t)
	_, docs, _ := strings.Cut(example, "<Start README.md>")
	docs, _, _ = strings.Cut(docs, "<Start src/main.rs>")
	for _, test := range []struct {
		language, manifest, dependency, version string
	}{
		{"go", "go.mod", "example.com/lib/v2", "v2.0.0"},
		{"python", "pyproject.toml", "pytest", ">=8,<9"},
		{"javascript", "package.json", "lodash", "^4.17.21"},
		{"typescript", "package.json", "typescript", "^5.8.0"},
	} {
		t.Run(test.language, func(t *testing.T) {
			parent := t.TempDir()
			packet := fmt.Sprintf("<Start PROJECT>\n"+`{"format":1,"name":"demo","language":%q,"dependencies":{%q:%q},"devDependencies":{}}`+
				"\n<End>\n<Start README.md>%s", test.language, test.dependency, test.version, docs)
			runTestCLI(t, binary, parent, packet, 0, "new", "-")
			dir := filepath.Join(parent, "demo")
			filename := filepath.Join(dir, test.manifest)
			body := readTestFile(t, filename)
			switch test.language {
			case "go":
				cmd := exec.Command("go", "mod", "edit", "-json", filename)
				cmd.Dir = dir
				output, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("parse go.mod: %v\n%s", err, output)
				}
				var module struct {
					Require []struct{ Path, Version string }
				}
				if err := json.Unmarshal(output, &module); err != nil {
					t.Fatal(err)
				}
				if len(module.Require) != 1 || module.Require[0].Path != test.dependency || module.Require[0].Version != test.version {
					t.Fatalf("unexpected Go dependencies: %+v", module.Require)
				}
			case "python":
				if !strings.Contains(string(body), `dependencies = ["pytest>=8,<9"]`) {
					t.Fatalf("unexpected Python manifest: %s", body)
				}
			default:
				var pkg struct{ Dependencies map[string]string }
				if err := json.Unmarshal(body, &pkg); err != nil {
					t.Fatal(err)
				}
				if pkg.Dependencies[test.dependency] != test.version {
					t.Fatalf("unexpected package.json dependencies: %v", pkg.Dependencies)
				}
			}
			if audit := runTestCLI(t, binary, parent, "", 0, "audit", dir); len(audit.Issues) != 0 {
				t.Fatalf("generated manifest has audit findings: %v", audit.Issues)
			}
		})
	}
}

func TestPromptExample(t *testing.T) {
	binary := buildTestCLI(t)
	promptOutput, err := exec.Command(binary, "prompt").Output()
	if err != nil {
		t.Fatal(err)
	}
	_, sample, found := strings.Cut(string(promptOutput), "\n````markdown\n")
	sample, _, closed := strings.Cut(sample, "\n````\n")
	if !found || !closed {
		t.Fatal("prompt lacks a complete fenced example")
	}
	exampleOutput, err := exec.Command(binary, "example").Output()
	if err != nil {
		t.Fatal(err)
	}
	if sample != strings.TrimSuffix(string(exampleOutput), "\n") {
		t.Fatal("prompt sample differs from the example command")
	}
	runTestCLI(t, binary, t.TempDir(), sample, 0, "check", "-")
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
