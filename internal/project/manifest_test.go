package project

import (
	"strings"
	"testing"
)

func TestLanguages(t *testing.T) {
	for _, v := range [][3]string{{"go", "example.org/lib", "v1.0.0"}, {"python", "pytest", ">=8"}, {"javascript", "lib", "^1"}, {"typescript", "@types/node", "22"}, {"rust", "serde", "1"}} {
		m := Project{1, "demo", v[0], map[string]any{v[1]: v[2]}, map[string]any{}}
		s, e := Manifest(m)
		if e != nil || !strings.Contains(s, v[1]) || !strings.Contains(s, v[2]) {
			t.Fatal(v, e, s)
		}
		m.Deps[v[1]] = "file:../other"
		if _, e = Manifest(m); e == nil {
			t.Error(v)
		}
	}
}

func TestGoDependencyMajorVersion(t *testing.T) {
	for _, test := range []struct {
		path, version string
		valid         bool
	}{
		{"example.com/lib", "v2.0.0", false},
		{"example.com/lib/v2", "v3.0.0", false},
		{"example.com/lib/v1", "v1.0.0", false},
		{"example.com/lib/v02", "v2.0.0", false},
		{"example.com/lib/v2.0", "v2.0.0", false},
		{"example.com/lib", "v1.0.0", true},
		{"example.com/lib/v2", "v2.0.0-rc.1", true},
		{"gopkg.in/yaml.v2", "v2.4.0", true},
		{"gopkg.in/yaml.v2", "v1.0.0", false},
		{"gopkg.in/yaml", "v1.0.0", false},
		{"gopkg.in/check.v1", "v0.0.0-20161208181325-20d25e280405", true},
	} {
		t.Run(test.path+"@"+test.version, func(t *testing.T) {
			project := Project{1, "demo", "go", map[string]any{test.path: test.version}, map[string]any{}}
			got, err := Manifest(project)
			if test.valid {
				if err != nil || !strings.Contains(got, test.path+" "+test.version+"\n") {
					t.Fatalf("want Go dependency, got %q, %v", got, err)
				}
			} else if err == nil {
				t.Fatalf("want module path and version to be rejected, got %q", got)
			}
		})
	}
}
