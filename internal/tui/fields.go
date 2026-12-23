package tui

import (
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

var languageNames = map[string]string{"go": "Go", "rust": "Rust", "typescript": "TypeScript", "javascript": "JavaScript", "python": "Python"}

// Use the terminal's default foreground for unselected options on both
// light and dark backgrounds. Leave the unused field title unstyled.
var formTheme = huh.ThemeFunc(func(dark bool) *huh.Styles {
	styles := huh.ThemeBase(dark)
	styles.Focused.Base = styles.Focused.Base.BorderForeground(lipgloss.Color("6"))
	styles.Focused.SelectSelector = accent.SetString("› ")
	styles.Focused.SelectedOption = accent
	styles.Focused.TextInput.Prompt = accent
	return styles
})

// Each Huh field owns editing and selection. The surrounding Bubble Tea
// model keeps navigation, validation and the write boundary in one place.
func (m *model) mount() {
	m.control = nil
	if m.report != "" {
		return
	}
	field := m.field()
	switch {
	case m.step < 0:
		choices := make([]huh.Option[int], len(menu))
		for i, item := range menu {
			choices[i] = huh.NewOption(item.label, i)
		}
		m.control = huh.NewSelect[int]().Options(choices...).Value(&m.selected)
	case m.options() != nil:
		opts := m.options()
		choices := make([]huh.Option[string], len(opts))
		for i, opt := range opts {
			label := opt
			if name := languageNames[opt]; field == "Language" && name != "" {
				label = name
			}
			if opt == "Automatic" {
				opt = ""
			}
			choices[i] = huh.NewOption(label, opt)
		}
		value := m.fields[field]
		m.control = huh.NewSelect[string]().Options(choices...).Value(&value)
	default:
		value := m.fields[field]
		placeholder := map[string]string{"Name": "my-project", "Parent directory": ".  (current folder)", "Directory": ".  (current folder)", "Packet file": "packet.md"}
		m.control = huh.NewInput().Placeholder(placeholder[field]).CharLimit(4096).Value(&value)
	}
	keys := huh.NewDefaultKeyMap()
	keys.Select.Filter.SetEnabled(false)
	m.control.WithKeyMap(keys).WithTheme(formTheme)
	m.control.Focus()
	m.sizeControl()
}

func (m *model) sizeControl() {
	if m.control == nil {
		return
	}
	m.control.WithWidth(max(26, min(76, m.width-6)))
	if m.step < 0 {
		m.control.WithHeight(min(len(menu), max(3, m.height-7)))
	} else if n := len(m.options()); n > 0 {
		m.control.WithHeight(min(n, max(2, m.height-8)))
	}
}

func (m *model) storeValue() {
	if m.step >= 0 {
		m.fields[m.field()] = m.control.GetValue().(string)
	}
}

func (m *model) paste(text string) {
	if m.width < 32 || m.height < 10 || m.report != "" || m.field() == "" || m.options() != nil {
		return
	}
	m.problem = ""
	text = strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return -1
		}
		return r
	}, text)
	m.control.Update(tea.PasteMsg{Content: text})
	m.storeValue()
}

func (m *model) edit(msg tea.KeyPressMsg) {
	if m.step < 0 || m.options() != nil {
		switch msg.String() {
		case "tab", " ", "space", "j":
			msg = tea.KeyPressMsg{Code: tea.KeyDown}
		case "k":
			msg = tea.KeyPressMsg{Code: tea.KeyUp}
		case "up", "down":
		default:
			return
		}
	} else if msg.String() == "ctrl+u" {
		m.fields[m.field()] = ""
		m.mount()
		return
	} else if msg.String() == "ctrl+v" {
		return
	}
	m.control.Update(msg)
	m.storeValue()
}
