package tui

import (
	"fmt"
	"strings"
	"unicode"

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
	return strings.Split(ansi.Hardwrap(clean(s), width, true), "\n")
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
		for i, item := range menu {
			label := item.label
			if width >= 68 {
				label = fmt.Sprintf("%-24s %s", label, item.description)
			}
			lines = append(lines, choice(i == m.selected, label))
		}
		focus = m.selected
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
			lines = []string{fmt.Sprintf("Step %d of %d    %s", m.step+1, len(menu[m.selected].steps), field), ""}
			hint = "Enter  Continue    Esc  Back"
			opts := m.options()
			if opts == nil {
				value := m.fields[field]
				lines = append(lines, wrap("> "+value+"▏", width)...)
				focus = len(lines) - 1
				if strings.Contains(strings.ToLower(field), "directory") {
					lines = append(lines, "", "Default is the current directory (.)")
				}
			} else {
				index := m.choices[field]
				for i, label := range opts {
					lines = append(lines, choice(i == index, label))
				}
				focus = 2 + index
				switch field {
				case "Language":
					tools := diagnostics.Doctor()["tools"].(map[string]bool)
					required := map[string][]string{"go": {"go"}, "rust": {"cargo"}, "python": {"python3"}, "typescript": {"node", "pnpm"}, "javascript": {"node", "pnpm"}}
					for _, tool := range required[opts[index]] {
						if !tools[tool] {
							lines = append(lines, "Missing tool: "+tool)
						}
					}
				case "Profile":
					if notes := project.Profiles[opts[index]]; len(notes) > 0 {
						lines = append(lines, "")
						lines = append(lines, wrap(strings.Join(notes, "  "), width)...)
					}
				case "Skills":
					lines = append(lines, "")
					lines = append(lines, wrap("Copy ponytail, ponytail-review and verification-before-completion from ~/.codex/skills. No downloads.", width)...)
				}
			}
			if m.problem != "" {
				lines = append(lines, "")
				lines = append(lines, wrap("! "+m.problem, width)...)
				focus = len(lines) - 1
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

func choice(active bool, label string) string {
	if active {
		return "› " + label
	}
	return "  " + label
}
