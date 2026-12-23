package tui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"dtemplate/internal/diagnostics"
	"dtemplate/internal/project"
	"dtemplate/internal/repository"
	"dtemplate/internal/seed"
)

type action struct {
	label, description string
	steps              []string
}

var menu = []action{
	{"Create project", "Start from local templates", []string{"Name", "Parent directory", "Language", "Profile", "Skills"}},
	{"Import Seed", "Validate a packet file and review the manifest", []string{"Packet file", "Parent directory", "Profile"}},
	{"Initialize repository", "Add missing documents and configuration", []string{"Directory", "Language", "Profile"}},
	{"Audit repository", "Check documents, manifest and skill drift", []string{"Directory", "Language", "Profile"}},
	{"Sync preview", "Inspect changes without writing", []string{"Directory", "Language", "Profile"}},
	{"Project skills", "Check local copies", []string{"Directory"}},
	{"Generate prompt", "View the Seed instructions", []string{"Profile"}},
	{"Doctor", "Locate optional toolchains", nil},
	{"Help", "Navigation and safety", nil},
}

const copySkillsLabel = "Copy trusted local skills"

const (
	scaffold = iota
	packet
	initRepo
	audit
	syncPreview
	inventory
	prompt
	doctor
	help
)

type model struct {
	previewID              int
	waiting                bool
	width, height          int
	selected, step, offset int
	fields                 map[string]string
	control                huh.Field
	report, problem        string
	confirm                func() (string, error)
}

func newModel() *model {
	m := &model{width: 80, height: 24, step: -1}
	m.mount()
	return m
}

func (m *model) field() string {
	if m.step < 0 || m.step >= len(menu[m.selected].steps) {
		return ""
	}
	return menu[m.selected].steps[m.step]
}

func (m *model) options() []string {
	var out []string
	switch m.field() {
	case "Language":
		out = project.Keys(project.Manifests)
	case "Profile":
		out = []string{"base"}
		for _, p := range project.Keys(project.Profiles) {
			if p != "base" {
				out = append(out, p)
			}
		}
	case "Skills":
		return []string{"Skip", copySkillsLabel}
	default:
		return nil
	}
	if m.selected >= initRepo && m.selected <= syncPreview {
		return append([]string{"Automatic"}, out...)
	}
	return out
}

func (m *model) keypress(msg tea.KeyPressMsg) bool {
	key := msg.String()
	oldStep, oldReport := m.step, m.report != ""
	defer func() {
		if m.step != oldStep || oldReport != (m.report != "") {
			m.mount()
		}
	}()

	if key == "ctrl+c" {
		return true
	}
	if m.width < 32 || m.height < 10 {
		return key == "q"
	}
	m.problem = ""
	if m.step < 0 {
		switch key {
		case "q", "esc":
			return true
		case "?":
			m.selected = help
			fallthrough
		case "enter":
			m.step = 0
			m.fields = map[string]string{}

			if len(menu[m.selected].steps) == 0 {
				m.review()
			}
		default:
			m.edit(msg)
		}
		return false
	}
	if key == "esc" {
		m.offset = 0
		m.report = ""
		m.confirm = nil
		m.step--
		return false
	}
	if m.report != "" {
		switch key {
		case "q":
			m.home()
		case "up":
			m.offset = max(0, m.offset-1)
		case "down":
			m.offset++
		case "pgdown":
			m.offset += max(1, m.height-7)
		case "pgup":
			m.offset = max(0, m.offset-max(1, m.height-7))
		case "enter":
			if m.confirm == nil {
				m.home()
			}
		case "y":
			if m.confirm != nil {
				msg, err := m.confirm()
				m.confirm = nil
				m.offset = 0
				if err != nil {
					msg = "Could not finish\n\n" + err.Error() + "\n\nInspect the destination before retrying."
				}
				m.report = msg
				m.step = 0
			}
		}
		return false
	}
	field := m.field()
	if key != "enter" {
		m.edit(msg)
		return false
	}
	m.storeValue()
	if len(m.options()) == 0 && strings.TrimSpace(m.fields[field]) == "" {
		if field == "Directory" || field == "Parent directory" {
			m.fields[field] = "."
		} else {
			m.problem = "Enter a value to continue."
			return false
		}
	}
	if field == "Parent directory" {
		if err := m.checkFolder(); err != nil {
			m.problem = err.Error()
			return false
		}
	}
	if field == "Name" && !project.ValidName(m.fields[field]) {
		m.problem = "Use lowercase kebab-case, starting with a letter, up to 64 characters."
		return false
	}
	m.step++
	if m.field() == "" {
		m.review()
	}
	return false
}

func (m *model) home() { m.step = -1; m.report = ""; m.offset = 0; m.confirm = nil }

func (m *model) review() {
	var err error
	d, p, l := m.fields["Directory"], m.fields["Profile"], m.fields["Language"]
	switch m.selected {
	case scaffold, packet:
		err = m.prepareProject()
		if err != nil {
			if problem := m.checkFolder(); problem != nil {
				m.step = slices.Index(menu[m.selected].steps, "Parent directory")
				m.problem = problem.Error()
				return
			}
		}
	case initRepo:
		var r map[string]any
		r, err = repository.PreviewInit(d, p, l)
		if err == nil {
			paths := r["files_created"].([]string)
			m.report = "Add missing files in " + d + "\n" + strings.Join(paths, "\n") + "\n\n" + summary(r)
			if len(paths) > 0 {
				m.confirm = func() (string, error) {
					result, e := repository.ApplyInit(d, p, l, paths)
					if e != nil {
						return "", e
					}
					return "Added " + strings.Join(paths, ", ") + "\n\n" + summary(result), nil
				}
			}
		}
	case audit, syncPreview, inventory:
		var r map[string]any
		cmd := map[int]string{audit: "audit", syncPreview: "sync", inventory: "skills"}[m.selected]
		r, err = repository.Inspect(cmd, d, p, l)
		if err == nil {
			m.report = summary(r)
		}
	case prompt:
		m.report = seed.Prompt(p)
	case doctor:
		m.report = diagnostics.Doctor()["text"].(string)
	case help:
		m.report = "Use arrows to move and Enter to select. Esc goes back. Ctrl+C quits. Ctrl+U clears a field.\n\nCreation and initialization require y on a preview. Other actions are read-only. Review generated code before running it. Use dtemplate --help for automation."
	}
	if err != nil {
		m.problem = err.Error()
		m.step--
	}
}
