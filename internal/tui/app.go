package tui

import (
	"strings"
	"unicode"
	"unicode/utf8"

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
	choices                map[string]int
	report, problem        string
	confirm                func() (string, error)
}

func newModel() *model { return &model{width: 80, height: 24, step: -1} }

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
		return []string{"Skip", "Copy trusted local skills"}
	default:
		return nil
	}
	if m.selected >= initRepo && m.selected <= syncPreview {
		return append([]string{"Automatic"}, out...)
	}
	return out
}

func (m *model) handle(key, text string) bool {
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
		case "up":
			m.selected = (m.selected + len(menu) - 1) % len(menu)
		case "down", "tab":
			m.selected = (m.selected + 1) % len(menu)
		case "?":
			m.selected = help
			fallthrough
		case "enter":
			m.step = 0
			m.fields = map[string]string{}
			m.choices = map[string]int{}
			if len(menu[m.selected].steps) == 0 {
				m.review()
			}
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
	options := m.options()
	if len(options) > 0 {
		i := m.choices[field]
		switch key {
		case "up":
			i = (i + len(options) - 1) % len(options)
		case "down", "tab", " ":
			i = (i + 1) % len(options)
		}
		m.choices[field] = i
		m.fields[field] = options[i]
		if options[i] == "Automatic" {
			m.fields[field] = ""
		}
	} else {
		value := m.fields[field]
		if key == "backspace" && value != "" {
			_, n := utf8.DecodeLastRuneInString(value)
			value = value[:len(value)-n]
		} else if key == "ctrl+u" {
			value = ""
		} else if text != "" {
			for _, r := range text {
				if unicode.IsPrint(r) && len(value) < 4096 {
					value += string(r)
				}
			}
		}
		m.fields[field] = value
	}
	if key != "enter" {
		return false
	}
	if len(options) == 0 && strings.TrimSpace(m.fields[field]) == "" {
		if field == "Directory" || field == "Parent directory" {
			m.fields[field] = "."
		} else {
			m.problem = "Enter a value to continue."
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
