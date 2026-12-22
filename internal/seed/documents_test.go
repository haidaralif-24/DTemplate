package seed

import (
	"dtemplate/assets"
	"dtemplate/internal/project"
	"strings"
	"testing"
)

func TestSeedDocuments(t *testing.T) {
	for _, file := range []string{"README.md", "SPEC.md", "AGENTS.md", "PLAN.md", "CHANGELOG.md"} {
		before, block, ok := strings.Cut(assets.Example, "<Start "+file+">\n")
		_, after, closed := strings.Cut(block, "<End>\n")
		if !ok || !closed {
			t.Errorf("example missing %s", file)
			continue
		}
		if _, _, err := Plan(before+after, "base"); err == nil || !strings.Contains(err.Error(), file) {
			t.Errorf("missing %s: %v", file, err)
		}
	}
	swapped := strings.NewReplacer("## Tasks", "## Milestones", "## Milestones", "## Tasks").Replace(assets.Example)
	if _, _, err := Plan(swapped, "base"); err == nil || !strings.Contains(err.Error(), "PLAN.md") {
		t.Errorf("out-of-order plan: %v", err)
	}
	for _, bad := range []struct{ file, original, replacement string }{
		{"PLAN.md", "## Tasks", "## Tasks\n## Notes"},

		{"PLAN.md", "## Dependencies", "## Dependencies\nTODO(dtemplate)"},
		{"CHANGELOG.md", "## Unreleased", "## Released"},
		{"CHANGELOG.md", "## Unreleased", "## Unreleased\n## Notes"},
	} {
		raw := strings.Replace(assets.Example, bad.original, bad.replacement, 1)
		if _, _, err := Plan(raw, "base"); err == nil || !strings.Contains(err.Error(), bad.file) {
			t.Errorf("%+v: %v", bad, err)
		}
	}
}

func TestReject(t *testing.T) {
	for _, p := range []string{"../escape", "/abs", ".git/config", "a/../../b", "README.MD", "Cargo.toml", "README.md/sub", "dtemplate.json", "DTEMPLATE.JSON", "dtemplate.json/x", "a\\b"} {
		if _, _, e := Plan(strings.Replace(assets.Example, "src/main.rs", p, 1), "base"); e == nil {
			t.Error(p)
		}
	}
	for _, s := range []string{assets.Example + "extra", strings.Replace(assets.Example, "<End>", "", 1), strings.Replace(assets.Example, "## Scope", "```\n## Scope\n```", 1), strings.Replace(assets.Example, `"format":1`, `"format":1,"format":1`, 1), strings.Replace(assets.Example, "## Overview", "## Status", 1)} {
		if _, _, e := Plan(s, "base"); e == nil {
			t.Error("accepted invalid packet")
		}
	}
}

func TestProfiles(t *testing.T) {
	for p, docs := range project.Profiles {
		s := assets.Example
		if p != "base" {
			if _, _, e := Plan(s, p); e == nil {
				t.Fatal("missing docs", p)
			}
		}
		for _, d := range docs {
			s += "<Start " + d + ">\nProject notes\n<End>\n"
		}
		if _, _, e := Plan(s, p); e != nil {
			t.Fatal(p, e)
		}
	}
}
