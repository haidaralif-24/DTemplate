package project

import (
	"maps"
	"strings"
	"testing"
)

func TestStarter(t *testing.T) {
	for language, entry := range map[string]string{"go": "main.go", "rust": "src/main.rs", "python": "main.py", "javascript": "main.js", "typescript": "main.ts"} {
		for profile, notes := range Profiles {
			files := starter("relay", language, profile)
			if !maps.Equal(files, starter("relay", language, profile)) || len(files) != 6+len(notes) {
				t.Fatalf("%s/%s: unexpected starter files %v", language, profile, Keys(files))
			}
			for _, path := range append(Keys(Sections), notes...) {
				if issues := DocIssues(path, files[path]); len(issues) > 0 {
					t.Errorf("%s/%s: %v", language, profile, issues)
				}
			}
			if !strings.Contains(files[entry], "Hello, relay!") || !strings.Contains(files["README.md"], "Hello, relay!") {
				t.Errorf("missing %s greeting", language)
			}
			if strings.HasSuffix(language, "script") && !strings.Contains(files["README.md"], "pnpm exec node") {
				t.Errorf("missing pnpm instructions for %s", language)
			}
		}
	}
}
