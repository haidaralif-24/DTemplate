package tui

import (
	"dtemplate/internal/project"
	"dtemplate/internal/repository"
	"dtemplate/internal/seed"
	"fmt"
	"path/filepath"
	"strings"
)

// Keep the original parent spelling so preflight can catch ambiguous link/.. paths.
func (m *model) parent() string {
	dir := m.fields["Parent directory"]
	if dir == "" {
		return "."
	}
	if m.selected == scaffold {
		parent, last := filepath.Split(strings.TrimRight(dir, "/"))
		if last == m.fields["Name"] {
			if parent == "" {
				return "."
			}
			return parent
		}
	}
	return dir
}

func (m *model) checkFolder() error {
	if m.selected == packet {
		return repository.CheckParent(m.parent())
	}
	return repository.Preflight(m.parent(), m.fields["Name"])
}

func (m *model) prepareProject() error {
	f := m.fields
	parent, profile := m.parent(), f["Profile"]
	var files project.Files
	var name string
	var err error
	var command string
	if m.selected == packet {
		raw, e := seed.ReadFile(f["Packet file"])
		if e != nil {
			return e
		}
		name, files, err = seed.Plan(raw, profile)
		command = "new " + quote(f["Packet file"])
	} else {
		copySkills := f["Skills"] == copySkillsLabel
		name, files, err = project.Scaffold(f["Name"], f["Language"], profile, copySkills)
		command = "scaffold " + name + " --language " + f["Language"]
		if copySkills {
			command += " --with-skills"
		}
	}
	if err != nil {
		return err
	}
	if err = repository.Preflight(parent, name); err != nil {
		return err
	}
	dest := filepath.Join(parent, name)
	m.report = fmt.Sprintf("Create %s\n\ndtemplate %s --profile %s --into %s\n\n%d files\n%s", dest, command, profile, quote(parent), len(files), strings.Join(project.Keys(files), "\n"))
	for _, path := range project.Manifests {
		if body := files[path]; body != "" {
			m.report += "\n\n" + path + "\n" + body
			break
		}
	}
	m.confirm = func() (string, error) {
		if e := repository.Preflight(parent, name); e != nil {
			return "", e
		}
		if e := repository.Create(dest, files); e != nil {
			return "", e
		}
		return "Created " + dest + "\n\nReview the files and follow README.md to verify the project.", nil
	}
	return nil
}

func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }
