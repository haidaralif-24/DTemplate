package tui

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"dtemplate/internal/diagnostics"
	"dtemplate/internal/project"
)

// Terminal control sequences in filenames and diagnostics must stay inert.
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || unicode.IsPrint(r) {
			return r
		}
		return '�'
	}, s)
}

func wrap(s string, width int) []string {
	return strings.Split(ansi.Wrap(clean(s), width, ""), "\n")
}

func (m *model) view() string {
	if m.width < 32 || m.height < 10 {
		return "Resize to at least 32 × 10"
	}
	width := min(84, m.width-4)
	title := "DTemplate"
	hint := "↑ ↓  Move    Enter  Select    ?  Help    q  Quit"
	var lines []string
	focus := 0
	if m.step < 0 {
		lines = strings.Split(m.control.View(), "\n")
		if m.height >= 17 {
			lines = append(lines, "", subtle.Render(ansi.Truncate(menu[m.selected].description, width, "…")))
		}
	} else {
		title += "  /  " + menu[m.selected].label
		if m.report != "" {
			lines = wrap(m.report, width)
			hint = "↑ ↓  Scroll    Esc  Back    q  Menu"
			if m.confirm != nil {
				hint = "y  Write files    Esc  Back    q  Cancel    ↑ ↓  Scroll"
			}
		} else {
			field := m.field()
			label := field
			if field == "Parent directory" && m.selected == scaffold {
				label = "Project location"
			}
			lines = []string{accent.Render(fmt.Sprintf("%02d / %02d", m.step+1, len(menu[m.selected].steps))) + "   " + label, ""}
			lines = append(lines, strings.Split(m.control.View(), "\n")...)
			hint = "Enter  Continue    Esc  Back"
			if m.options() != nil {
				hint = "↑ ↓  Choose    Enter  Continue    Esc  Back"
			}
			if m.problem != "" {
				for _, line := range wrap("! "+m.problem, width) {
					lines = append(lines, warning.Render(line))
				}
				focus = len(lines) - 1
			} else if m.height >= 15 {
				lines = append(lines, "")
				for _, line := range wrap(m.detail(), width) {
					lines = append(lines, subtle.Render(line))
				}
			}
		}
	}
	if ansi.StringWidth(title) > width {
		title = menu[m.selected].label
	}
	if ansi.StringWidth(hint) > width {
		hint = "Enter Next · Esc Back"
		if m.step < 0 {
			hint = "↑ ↓ Move · Enter Open · q Quit"
		}
		if m.report != "" {
			hint = "↑ ↓ Scroll · Esc Back"
		}
		if m.confirm != nil {
			hint = "y Write · Esc Back · q Cancel"
		}
	}
	if m.confirm != nil && m.waiting {
		hint = "Preparing preview…"
	}
	height := m.height - 6
	if m.report == "" {
		m.offset = max(0, focus-height+1)
	}
	m.offset = min(m.offset, max(0, len(lines)-height))
	end := min(len(lines), m.offset+height)
	rule := strings.Repeat("─", width)
	if m.report == "" {
		title = accent.Render(title)
		rule = subtle.Render(rule)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "  %s\n  %s\n", title, rule)
	for _, s := range lines[m.offset:end] {
		fmt.Fprintln(&b, "  "+s)
	}
	if len(lines) > height {
		fmt.Fprintf(&b, "  %d–%d / %d\n", m.offset+1, end, len(lines))
	}
	fmt.Fprintf(&b, "  %s\n  %s", rule, hint)
	return b.String()
}

var (
	accent  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	subtle  = lipgloss.NewStyle().Faint(true)
	warning = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("1"))
)

func (m *model) detail() string {
	switch m.field() {
	case "Name":
		return "Use lowercase letters, numbers and hyphens. Start with a letter."
	case "Parent directory":
		if m.selected == scaffold {
			return "Create  " + filepath.Join(m.parent(), m.fields["Name"]) + "\nChoose an existing parent or enter the full project path."
		}
		return "Choose an existing parent. The packet supplies the project name."
	case "Directory":
		return "Leave blank to use the current folder."
	case "Packet file":
		return "Select a local Seed v1 file. No code will run."
	case "Language":
		lang := m.control.GetValue().(string)
		if lang == "" {
			return "Use project configuration or detect the root manifest."
		}
		tools := diagnostics.Doctor()["tools"].(map[string]bool)
		required := map[string][]string{"go": {"go"}, "rust": {"cargo"}, "python": {"python3"}, "typescript": {"node", "pnpm"}, "javascript": {"node", "pnpm"}}
		note := project.Manifests[lang]
		for _, tool := range required[lang] {
			if !tools[tool] {
				note += "    Missing tool: " + tool
			}
		}
		return note
	case "Profile":
		profile := m.control.GetValue().(string)
		if profile == "" {
			return "Use project configuration or the base profile."
		}
		if notes := project.Profiles[profile]; len(notes) > 0 {
			return "Additional files  " + strings.Join(notes, "  ")
		}
		return "The five standard project documents."
	case "Skills":
		return "Optional copies from ~/.codex/skills\nponytail · ponytail-review · verification-before-completion\nNo downloads. Choose Skip to continue without local skills."
	}
	return ""
}
