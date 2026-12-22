package skills

import (
	"testing"
)

func TestSkillHeader(t *testing.T) {
	if !skillHeader("---\r\nname: \"ponytail\"\r\n---\r\nBody", "ponytail") {
		t.Fatal("rejected quoted name with CRLF")
	}
	for _, text := range []string{"---\n---\nname: ponytail\n---\nBody", "---\nname: ponytail\n---\n ", "name: ponytail\n---\nx", "---\nname: ponytail\n---\n\x00"} {
		if skillHeader(text, "ponytail") {
			t.Errorf("accepted %q", text)
		}
	}
}
