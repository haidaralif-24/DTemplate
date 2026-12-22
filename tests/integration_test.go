package tests

import (
	"dtemplate/assets"
	"dtemplate/internal/cli"
	"dtemplate/internal/project"
	"dtemplate/internal/repository"
	"dtemplate/internal/seed"
	"dtemplate/internal/skills"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func snapshot(t *testing.T, dir string) project.Files {
	t.Helper()
	files := project.Files{}
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		name, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		files[name] = string(readTestFile(t, p))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestScaffoldMatrixCLI(t *testing.T) {
	bin := buildTestCLI(t)
	dir := t.TempDir()
	for language := range project.Manifests {
		for profile := range project.Profiles {
			name := language + "-" + profile
			args := []string{"scaffold", name, "--language", language, "--profile", profile, "--non-interactive"}
			preview := runTestCLI(t, bin, dir, "", 0, append(args, "--dry-run")...)
			dest := filepath.Join(dir, name)
			if _, err := os.Lstat(dest); !os.IsNotExist(err) || preview.Created {
				t.Fatal("dry-run wrote", dest)
			}
			result := runTestCLI(t, bin, dir, "", 0, args...)
			files := snapshot(t, dest)
			if !result.Created || !slices.Equal(project.Keys(files), preview.Files) || files[".gitignore"] == "" || files[project.Manifests[language]] == "" || len(files) != 9+len(project.Profiles[profile]) {
				t.Fatal(name, preview.Files, project.Keys(files))
			}
			runTestCLI(t, bin, dir, "", 0, "audit", name)
		}
	}
}

func TestMaintenanceCLI(t *testing.T) {
	bin := buildTestCLI(t)
	dir := t.TempDir()
	for _, args := range [][]string{{"help"}, {"version"}, {"doctor"}, {"prompt", "--profile", "ai"}, {"schema"}, {"example"}, {"completion", "bash"}, {"completion", "fish"}, {"completion", "zsh"}} {
		r := runTestCLI(t, bin, dir, "", 0, append(args, "--non-interactive")...)
		if r.Text == "" && args[0] != "schema" {
			t.Fatal(args)
		}
	}
	for _, args := range [][]string{{"sync"}, {"completion", "other"}, {"scaffold", "../bad", "--language", "go"}, {"scaffold", "demo"}, {"doctor", "--with-skills"}, {"new", "-", "--dry-run"}, {"audit", "--json"}, {"skills", "install"}} {
		runTestCLI(t, bin, dir, "", 2, args...)
	}
	skillHome(t)
	runTestCLI(t, bin, dir, "", 0, "scaffold", "demo", "--language", "go", "--with-skills")
	dest := filepath.Join(dir, "demo")
	runTestCLI(t, bin, dest, "", 0, "audit")
	p := filepath.Join(dest, skills.Directory, "ponytail", "SKILL.md")
	if err := os.WriteFile(p, append(readTestFile(t, p), "changed"...), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dest, "PLAN.md")); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, dest)
	for range 2 {
		r := runTestCLI(t, bin, dest, "", 0, "sync", "--dry-run")
		if len(r.Issues) != 2 || !strings.Contains(r.Issues[0], "PLAN.md") || !strings.Contains(r.Issues[1], "modified") {
			t.Fatal(r)
		}
	}
	runTestCLI(t, bin, dest, "", 1, "audit")
	r := runTestCLI(t, bin, dest, "", 0, "skills", "list", ".")
	if r.Skills["ponytail"] != "modified" {
		t.Fatal(r)
	}
	runTestCLI(t, bin, dir, "", 2, "scaffold", "demo", "--language", "go")
	runTestCLI(t, bin, dir, "", 2, "scaffold", "Demo", "--language", "go")
	if !maps.Equal(before, snapshot(t, dest)) {
		t.Fatal("repository changed")
	}
}

func TestAdoptionPreflight(t *testing.T) {
	for _, cfg := range []string{`{"profile":"base","language":"go"}`, `{"format":1,"language":"go"}`, `{"format":1,"profile":"base","language":"go","skills":{}}`, `{"format":1,"profile":"base","language":"go","extra":["go.mod/x.md"]}`} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "dtemplate.json"), []byte(cfg), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := repository.Inspect("init", dir, "base", "go"); err == nil || len(snapshot(t, dir)) != 1 {
			t.Fatal(cfg, err)
		}
	}
	for _, p := range []string{"go.mod", "AGENTS.md", "dtemplate.json"} {
		dir := t.TempDir()
		if err := os.Symlink("other", filepath.Join(dir, p)); err != nil {
			t.Fatal(err)
		}
		if _, err := repository.Inspect("init", dir, "", "go"); err == nil {
			t.Fatal(p)
		}
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) != 1 {
			t.Fatal(entries, err)
		}
	}
	if os.Geteuid() != 0 {
		dir := t.TempDir()
		if err := os.Chmod(dir, 0500); err != nil {
			t.Fatal(err)
		}
		defer os.Chmod(dir, 0700)
		if _, err := repository.Inspect("init", dir, "", "go"); !os.IsPermission(err) {
			t.Fatal(err)
		}
	}
}

func TestReviewRegressions(t *testing.T) {
	if _, _, err := cli.ParseArgs([]string{"init", "", "--language", "go"}); err == nil {
		t.Error("empty target accepted")
	}
	local, outside := t.TempDir(), t.TempDir()
	sub := filepath.Join(outside, "sub")
	if err := os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(sub, filepath.Join(local, "link")); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.Inspect("init", local+"/link/..", "", "go"); err == nil || len(snapshot(t, outside)) != 0 {
		t.Error("ambiguous path accepted")
	}
	if _, err := cli.Run([]string{"scaffold", "build"}, map[string]string{"--language": "rust", "--dry-run": "1", "--into": local}); err == nil {
		t.Error("reserved Cargo binary accepted")
	}
	r, err := cli.Run([]string{"scaffold", "fmt"}, map[string]string{"--language": "go", "--dry-run": "1", "--into": local})
	if err != nil || !strings.HasPrefix(r["manifest"].(string), "module example.com/fmt\n") {
		t.Error("ambiguous Go module", err)
	}
	if len(project.DocIssues("CHANGELOG.md", "## Unreleased\n~~~\n~~~")) == 0 {
		t.Error("empty fence accepted")
	}
}

func TestUnsafeParentAndInterruptedProject(t *testing.T) {
	local, other := t.TempDir(), t.TempDir()
	if err := os.Symlink(other, filepath.Join(local, "link")); err != nil {
		t.Fatal(err)
	}
	if _, err := cli.Run([]string{"scaffold", "demo"}, map[string]string{"--language": "go", "--into": local + "/link/..", "--dry-run": "1"}); err == nil {
		t.Error("cleaned ambiguous parent")
	}
	dest := filepath.Join(local, "partial")
	if err := repository.Create(dest, project.Files{"a": "retained", "a/b": "blocked"}); err == nil {
		t.Fatal("expected incomplete project")
	}
	if err := repository.Create(dest, project.Files{"a": "overwrite"}); err == nil || string(readTestFile(t, filepath.Join(dest, "a"))) != "retained" {
		t.Fatal("partial output replaced")
	}
}

func TestRoundTrip(t *testing.T) {
	name, f, e := seed.Plan(assets.Example, "base")
	if e != nil {
		t.Fatal(e)
	}
	_, ff, e := seed.Plan("````markdown\n"+strings.ReplaceAll(assets.Example, "\n", "\r\n")+"````", "base")
	if e != nil || !reflect.DeepEqual(f, ff) {
		t.Fatal(e)
	}
	dir := filepath.Join(t.TempDir(), name)
	if e = repository.Create(dir, f); e != nil {
		t.Fatal(e)
	}
	if repository.Create(dir, f) == nil {
		t.Fatal("overwrote project")
	}
	r, e := repository.Inspect("audit", dir, "", "")
	if e != nil || len(r["issues"].([]string)) != 0 {
		t.Fatal(e, r)
	}
}

func buildTestCLI(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "dtemplate")
	if output, err := exec.Command("go", "build", "-o", binary, "../cmd/dtemplate").CombinedOutput(); err != nil {
		t.Fatalf("build dtemplate: %v\n%s", err, output)
	}
	return binary
}

func TestCommandName(t *testing.T) {
	binary := buildTestCLI(t)
	out, err := exec.Command(binary, "--help").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "dtemplate audit") {
		t.Errorf("unexpected help: %v\n%s", err, out)
	}
	out, err = exec.Command(binary, "unknown-command").CombinedOutput()
	if err == nil || !strings.HasPrefix(string(out), "dtemplate: ") {
		t.Errorf("unexpected diagnostic: %v\n%s", err, out)
	}
}

type cliTestResult struct {
	Files     []string
	Text      string
	Skills    map[string]string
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
		if string(readTestFile(t, filepath.Join(dest, "dtemplate.json"))) != project.Pretty(project.Config{Format: 1, Profile: "base", Language: "rust"}) {
			t.Fatal("unexpected Rust project config")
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
	_, docs, _ := strings.Cut(assets.Example, "<Start README.md>")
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
		packet := strings.Replace(assets.Example, `"format":1`, `"format":2,"`+field+`":1`, 1)
		_, _, err := seed.Plan(packet, "base")
		if err == nil || !strings.Contains(err.Error(), "duplicate key") {
			t.Errorf("format and %s: want duplicate key error, got %v", field, err)
		}
	}
	dir := t.TempDir()
	config := `{"format":1,"profile":"systems","Profile":"base","language":"go"}`
	if err := os.WriteFile(filepath.Join(dir, "dtemplate.json"), []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.Inspect("audit", dir, "", ""); err == nil || !strings.Contains(err.Error(), "duplicate key") {
		t.Errorf("profile and Profile: want duplicate key error, got %v", err)
	}
}

func TestTUIRejectsAutomation(t *testing.T) {
	bin, dir := buildTestCLI(t), t.TempDir()
	runTestCLI(t, bin, dir, "", 2, "tui", "--non-interactive")
	cmd := exec.Command(bin, "tui")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err == nil || cmd.ProcessState.ExitCode() != 2 || !strings.Contains(string(out), "interactive terminal") {
		t.Fatal(string(out), err)
	}
}
