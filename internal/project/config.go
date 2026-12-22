package project

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Files map[string]string

var Sections = map[string][]string{
	"PLAN.md":      {"Milestones", "Tasks", "Dependencies", "Current state"},
	"CHANGELOG.md": {"Unreleased"},
	"README.md":    {"Overview", "Status", "Quick start", "Verification"},
	"SPEC.md":      {"Goal", "Scope", "Design", "Acceptance criteria"},
	"AGENTS.md":    {"Workflow", "Boundaries", "Checks", "Handoff"}}
var Profiles = map[string][]string{"base": {}, "systems": {"ARCHITECTURE.md", "BENCHMARKS.md"}, "web": {"ARCHITECTURE.md", "DEPLOYMENT.md"}, "ai": {"ARCHITECTURE.md", "EVALUATION.md", "DEPLOYMENT.md"}, "embedded": {"HARDWARE.md", "ARCHITECTURE.md", "BENCHMARKS.md"}, "research": {"METHODS.md", "SOURCES.md"}}
var Manifests = Files{"rust": "Cargo.toml", "go": "go.mod", "python": "pyproject.toml", "typescript": "package.json", "javascript": "package.json"}

type Config struct {
	Format   int               `json:"format"`
	Profile  string            `json:"profile"`
	Language string            `json:"language"`
	Extra    []string          `json:"extra,omitempty"`
	Skills   map[string]string `json:"skills,omitempty"`
}

func Keys[M ~map[string]V, V any](m M) []string { return slices.Sorted(maps.Keys(m)) }

func Match(pattern, s string) bool { return regexp.MustCompile("^(" + pattern + ")$").MatchString(s) }

func Safe(p string) bool {
	if len(p) > 512 {
		return false
	}
	for _, v := range strings.Split(p, "/") {
		if len(v) > 200 || !Match(`[a-zA-Z0-9_][a-zA-Z0-9_.-]*`, v) || strings.HasSuffix(v, ".") {
			return false
		}
	}
	return true
}

func Strict(s string, out any) error {
	if !utf8.ValidString(s) {
		return fmt.Errorf("expected UTF-8 JSON")
	}
	d := json.NewDecoder(strings.NewReader(s))
	var walk func(int) error
	walk = func(depth int) error {
		if depth > 12 {
			return fmt.Errorf("JSON nested too deeply")
		}
		t, e := d.Token()
		if e != nil {
			return e
		}
		if t != json.Delim('{') && t != json.Delim('[') {
			return nil
		}
		seen := map[string]bool{}
		for d.More() {
			if t == json.Delim('{') {
				k, e := d.Token()
				if e != nil {
					return e
				}
				key := k.(string)
				if depth == 0 {
					// The decoder matches top-level struct fields case-insensitively.
					key = strings.Map(func(r rune) rune {
						for {
							next := unicode.SimpleFold(r)
							if next <= r {
								return next
							}
							r = next
						}
					}, key)
				}
				if seen[key] {
					return fmt.Errorf("duplicate key %q", k)
				}
				seen[key] = true
			}
			if e := walk(depth + 1); e != nil {
				return e
			}
		}
		_, e = d.Token()
		return e
	}
	if e := walk(0); e != nil {
		return e
	}
	if _, e := d.Token(); e != io.EOF {
		return fmt.Errorf("unexpected trailing JSON")
	}
	d = json.NewDecoder(strings.NewReader(s))
	d.DisallowUnknownFields()
	return d.Decode(out)
}
