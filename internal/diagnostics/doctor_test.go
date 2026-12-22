package diagnostics

import "testing"

func TestDoctorMissingTools(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for tool, available := range Doctor()["tools"].(map[string]bool) {
		if available {
			t.Error(tool)
		}
	}
}
