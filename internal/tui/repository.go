package tui

import (
	"dtemplate/internal/project"
	"fmt"
	"strings"
)

func summary(r map[string]any) string {
	var b strings.Builder
	fmt.Fprintln(&b, r["directory"])
	if states, ok := r["skills"].(map[string]string); ok {
		for _, name := range project.Keys(states) {
			fmt.Fprintf(&b, "%-32s %s\n", name, states[name])
		}
		return b.String()
	}
	c := r["config"].(project.Config)
	fmt.Fprintf(&b, "%s / %s\n\n", c.Language, c.Profile)
	issues := r["issues"].([]string)
	if len(issues) == 0 {
		b.WriteString("No structural issues.")
	} else {
		fmt.Fprintf(&b, "%d findings\n%s", len(issues), strings.Join(issues, "\n"))
	}
	return b.String()
}
