package tui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"dtemplate/assets"
	"dtemplate/internal/project"
	"dtemplate/internal/repository"
)

func (m *model) handle(key, text string) bool {
	if text != "" {
		m.paste(text)
		return false
	}
	code := map[string]rune{"enter": tea.KeyEnter, "esc": tea.KeyEsc, "up": tea.KeyUp, "down": tea.KeyDown, "pgdown": tea.KeyPgDown}
	if key == "ctrl+u" {
		return m.keypress(tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
	}
	if c, ok := code[key]; ok {
		return m.keypress(tea.KeyPressMsg{Code: c})
	}
	return m.keypress(tea.KeyPressMsg{Code: rune(key[0]), Text: key})
}

func press(m *model, keys ...string) {
	for _, k := range keys {
		m.handle(k, "")
	}
}

func start(index int) *model {
	m := newModel()
	m.selected = index
	press(m, "enter")
	return m
}

func selectValue(t *testing.T, m *model, value string) {
	t.Helper()
	if i := slices.Index(m.options(), value); i >= 0 {
		for range i {
			press(m, "down")
		}
	} else if m.options() == nil {
		m.handle("", value)
	} else {
		t.Fatalf("missing option %s", value)
	}
	press(m, "enter")
}

func TestWizard(t *testing.T) {
	for lang := range project.Manifests {
		for profile := range project.Profiles {
			dir := t.TempDir()
			m := start(scaffold)
			for _, v := range []string{"relay", dir, lang, profile, "Skip"} {
				selectValue(t, m, v)
			}
			if m.confirm == nil || !strings.Contains(m.report, "relay") {
				t.Fatal(m.problem, m.report)
			}
			press(m, "esc")
			if entries, err := os.ReadDir(dir); err != nil || len(entries) > 0 {
				t.Fatal(entries, err)
			}
			press(m, "enter", "y")
			_, files, err := project.Scaffold("relay", lang, profile, false)
			if err != nil {
				t.Fatal(err)
			}
			for p, body := range files {
				b, err := os.ReadFile(filepath.Join(dir, "relay", p))
				if err != nil || string(b) != body {
					t.Fatal(p, err, m.report)
				}
			}
		}
	}
}

func TestPacketAndAdoption(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "packet.md")
	if err := os.WriteFile(src, []byte(assets.Example), 0600); err != nil {
		t.Fatal(err)
	}
	m := start(packet)
	for _, v := range []string{src, dir, "base"} {
		selectValue(t, m, v)
	}
	if m.confirm == nil {
		t.Fatal(m.problem)
	}
	if err := os.WriteFile(src, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	press(m, "y")
	dest := filepath.Join(dir, "hello-relay")
	if r, err := repository.Inspect("audit", dest, "", ""); err != nil || len(r["issues"].([]string)) != 0 {
		t.Fatal(r, err)
	}
	m = start(initRepo)
	for _, v := range []string{dir, "go", "base"} {
		selectValue(t, m, v)
	}
	if m.confirm == nil {
		t.Fatal(m.problem)
	}
	readme := filepath.Join(dir, "README.md")
	if err := os.WriteFile(readme, []byte("mine"), 0600); err != nil {
		t.Fatal(err)
	}
	press(m, "y")
	if !strings.Contains(m.report, "changed") {
		t.Fatal(m.report)
	}
	if _, err := os.Stat(filepath.Join(dir, "AGENTS.md")); !os.IsNotExist(err) {
		t.Fatal("stale preview wrote")
	}
	m = start(initRepo)
	for _, v := range []string{dir, "go", "base"} {
		selectValue(t, m, v)
	}
	press(m, "y")
	if b, err := os.ReadFile(readme); err != nil || string(b) != "mine" {
		t.Fatal(err)
	}
	for _, index := range []int{audit, syncPreview, inventory, prompt, doctor, help} {
		m = start(index)
		if m.field() == "Directory" {
			selectValue(t, m, dir)
		}
		for range len(menu[index].steps) {
			if m.field() != "" {
				press(m, "enter")
			}
		}
		if m.report == "" || m.confirm != nil {
			t.Fatal(index, m.problem)
		}
	}
}

func TestCancelAndMissingSkills(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	m := start(scaffold)
	for _, v := range []string{"demo", dir, "go", "web", "Copy trusted local skills"} {
		selectValue(t, m, v)
	}
	if m.problem == "" || m.confirm != nil {
		t.Fatal("missing skills accepted")
	}
	press(m, "esc", "esc", "esc", "esc", "esc")
	if m.step != -1 || !m.handle("q", "") {
		t.Fatal("navigation")
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) > 0 {
		t.Fatal(entries, err)
	}
}

func TestResizeAndEscape(t *testing.T) {
	m := start(scaffold)
	m.handle("", "relay")
	m.width, m.height = 20, 6
	if !strings.Contains(m.view(), "Resize") {
		t.Fatal(m.view())
	}
	m.width, m.height = 72, 20
	if !strings.Contains(m.view(), "relay") {
		t.Fatal(m.view())
	}
	m.report = "bad\x1b[2J" + strings.Repeat("\nrow", 50)
	press(m, "pgdown")
	if strings.Contains(m.view(), "\x1b") || m.offset == 0 {
		t.Fatal("unsafe or unscrollable view")
	}
}

func TestInputGuardrails(t *testing.T) {
	m := start(scaffold)
	m.handle("", "../bad")
	press(m, "enter")
	if m.field() != "Name" || m.problem == "" {
		t.Error("name accepted")
	}
	m = start(scaffold)
	for _, v := range []string{"test", t.TempDir(), "go", "base", "Skip"} {
		selectValue(t, m, v)
	}
	m.width = 10
	press(m, "y")
	if m.confirm == nil {
		t.Error("invisible confirmation accepted")
	}
}

func TestProjectFolder(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	m := start(scaffold)
	selectValue(t, m, "dnotes")
	selectValue(t, m, "missing/parent")
	if m.field() != "Parent directory" || !strings.Contains(m.problem, "parent") || strings.Contains(m.problem, "lstat") {
		t.Fatalf("late or unclear parent error: %s %q", m.field(), m.problem)
	}
	press(m, "ctrl+u")
	selectValue(t, m, "dnotes")
	if m.field() != "Language" {
		t.Fatal(m.field(), m.problem)
	}
	for _, v := range []string{"go", "base", "Skip"} {
		selectValue(t, m, v)
	}
	if m.confirm == nil || !strings.Contains(m.report, "Create dnotes\n") {
		t.Fatal(m.problem, m.report)
	}
	if _, err := os.Stat("dnotes"); !os.IsNotExist(err) {
		t.Fatal("wrote before confirmation")
	}
	press(m, "y")
	if _, err := os.Stat("dnotes/go.mod"); err != nil {
		t.Fatal(err)
	}
	m = start(scaffold)
	selectValue(t, m, "dnotes")
	selectValue(t, m, "dnotes")
	if m.field() != "Parent directory" || !strings.Contains(m.problem, "already exists") {
		t.Fatal("nested destination", m.problem)
	}
}

func TestDestinationChangedDuringWizard(t *testing.T) {
	dir := t.TempDir()
	m := start(scaffold)
	for _, s := range []string{"dnotes", dir, "go", "base"} {
		selectValue(t, m, s)
	}
	if err := os.Mkdir(filepath.Join(dir, "dnotes"), 0700); err != nil {
		t.Fatal(err)
	}
	press(m, "enter")
	if m.field() != "Parent directory" || m.problem == "" || m.confirm != nil {
		t.Fatalf("destination conflict reported at %s", m.field())
	}
}
