package diagnostics

import (
	"fmt"
	"os/exec"
	"strings"
)

func Doctor() map[string]any {
	found := map[string]bool{}
	var text strings.Builder
	for _, tool := range []string{"cargo", "go", "node", "pnpm", "python3"} {
		_, err := exec.LookPath(tool)
		found[tool] = err == nil
		status := "available"
		if err != nil {
			status = "missing"
		}
		fmt.Fprintln(&text, tool, status)
	}
	return map[string]any{"tools": found, "text": text.String()}
}
