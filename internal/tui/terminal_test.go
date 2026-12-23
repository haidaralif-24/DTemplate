package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestBubbleTeaSession(t *testing.T) {
	m := newModel()
	var _ tea.Model = m
	if v := m.View(); !v.AltScreen || !strings.Contains(v.Content, "Create project") {
		t.Fatal("missing dashboard")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.Update(tea.PasteMsg{Content: "relay"})
	m.Update(tea.WindowSizeMsg{Width: 24, Height: 7})
	if !strings.Contains(m.View().Content, "Resize") {
		t.Fatal("small terminal")
	}
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if !strings.Contains(m.View().Content, "relay") {
		t.Fatal("lost input on resize")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if m.fields["Name"] != "rela" {
		t.Fatal(m.fields)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	if m.selected != packet {
		t.Fatal("arrow navigation")
	}
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if cmd == nil {
		t.Fatal("Ctrl+C did not quit")
	}
}

func TestBubbleTeaConfirmation(t *testing.T) {
	m := start(scaffold)
	for _, v := range []string{"demo", t.TempDir(), "go", "web"} {
		selectValue(t, m, v)
	}
	_, ready := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if ready == nil || m.confirm == nil {
		t.Fatal("no pending preview")
	}
	y := tea.KeyPressMsg{Code: 'y', Text: "y"}
	m.Update(y)
	if m.confirm == nil {
		t.Fatal("typeahead confirmed")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	_, next := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if next == nil {
		t.Fatal("missing second preview")
	}
	m.Update(ready())
	m.Update(y)
	if m.confirm == nil {
		t.Fatal("stale timer enabled confirmation")
	}
	m.Update(next())
	m.Update(tea.PasteMsg{Content: "y\n"})
	m.Update(tea.KeyReleaseMsg{Code: 'y', Text: "y"})
	if m.confirm == nil {
		t.Fatal("paste or release confirmed")
	}
	m.Update(y)
	if !strings.Contains(m.report, "Created ") {
		t.Fatal(m.report)
	}
}

func TestAllChoicesVisible(t *testing.T) {
	m := newModel()
	if !strings.Contains(strings.Split(m.view(), "Start from local templates")[0], "Help") {
		t.Fatal("last dashboard action hidden")
	}
	press(m, "enter")
	for _, s := range []string{"dnotes", t.TempDir(), "go", "base"} {
		selectValue(t, m, s)
	}
	if !strings.Contains(m.view(), "Copy trusted local skills") {
		t.Fatal("skill opt-in hidden")
	}
}
