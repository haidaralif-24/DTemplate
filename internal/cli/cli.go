package cli

import (
	"dtemplate/assets"
	"dtemplate/internal/diagnostics"
	"dtemplate/internal/project"
	"dtemplate/internal/repository"
	"dtemplate/internal/seed"
	"dtemplate/internal/textfile"
	"dtemplate/internal/tui"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
)

const version = "1.0.1"
const help = `DTemplate ` + version + ` • dtemplate
  dtemplate tui                           Open interactive workflows
  dtemplate scaffold NAME --language LANG [--into DIR] [--dry-run] [--with-skills]
  dtemplate skills list [DIR]             Inspect local project copies
  dtemplate sync [DIR] --dry-run          Preview repository findings
  dtemplate doctor                        Locate optional starter tools
  dtemplate version                       Print build version
  dtemplate completion bash|zsh|fish      Print shell completion script
  dtemplate prompt [--profile NAME]       Print an AI prompt
  dtemplate example                       Print a working Rust packet
  dtemplate schema --json                 Describe the format and profiles
  dtemplate check [FILE|-]                Preview a packet
  dtemplate new [FILE|-] [--into DIR]     Create a new project
  dtemplate init [DIR] [--language LANG]  Add missing documents and config
  dtemplate audit [DIR] [--language LANG] Check documents, manifest and skills
Languages: rust, go, python, javascript, typescript.
Use --profile base|systems|web|ai|embedded|research with scaffold, prompt,
check, new, init, audit or sync. Default is base unless configured.
Exit 0 on success, 1 for audit findings, 2 for invalid input or I/O errors.
Use --json --non-interactive for agents. Omitted input reads a pipe
or the interactive macOS clipboard in a terminal. No code or installs run.
`

type Result = map[string]any

func readCommand(cmd *exec.Cmd) (string, error) {
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	if err := cmd.Start(); err != nil {
		return "", err
	}
	packet, readErr := textfile.Read(stdout)
	// Closing the pipe unblocks a producer that reaches the limit.
	_ = stdout.Close()
	waitErr := cmd.Wait()
	if readErr != nil {
		return "", readErr
	}
	if waitErr != nil {
		return "", waitErr
	}
	return packet, nil
}

func input(p string, agent bool) (string, error) {
	if p != "" && p != "-" {
		return seed.ReadFile(p)
	}
	st, e := os.Stdin.Stat()
	if e != nil {
		return "", e
	}
	if p == "" && st.Mode()&os.ModeCharDevice != 0 {
		if agent || runtime.GOOS != "darwin" {
			return "", fmt.Errorf("provide a packet path or pipe stdin")
		}
		return readCommand(exec.Command("/usr/bin/pbpaste"))
	}
	return textfile.Read(os.Stdin)
}

func Run(pos []string, flags map[string]string) (Result, error) {
	cmd := pos[0]
	p := ""
	if len(pos) > 1 {
		p = pos[1]
	}
	for _, flag := range project.Keys(flags) {
		valid := true
		switch flag {
		case "--profile":
			valid = slices.Contains([]string{"prompt", "new", "check", "init", "audit", "sync", "scaffold"}, cmd)
		case "--language":
			valid = cmd == "scaffold" || cmd == "init" || cmd == "audit" || cmd == "sync"
		case "--into":
			valid = cmd == "new" || cmd == "check" || cmd == "scaffold"
		case "--dry-run":
			valid = cmd == "scaffold" || cmd == "sync"
		case "--with-skills":
			valid = cmd == "scaffold"
		}
		if !valid {
			return nil, fmt.Errorf("%s does not accept %s", cmd, flag)
		}
	}
	switch cmd {
	case "tui":
		if len(flags) != 0 || len(pos) != 1 {
			return nil, fmt.Errorf("use dtemplate tui without arguments or automation flags")
		}
		err := tui.Run()
		return Result{"text": ""}, err
	case "help":
		return Result{"text": help}, nil
	case "version", "doctor":
		if len(pos) != 1 {
			return nil, fmt.Errorf("unexpected argument for %s", cmd)
		}
		if cmd == "version" {
			return Result{"version": version, "text": "dtemplate " + version + "\n"}, nil
		}
		return diagnostics.Doctor(), nil
	case "completion":
		return completion(p)
	case "skills":
		if p != "list" {
			return nil, fmt.Errorf("use dtemplate skills list [DIR]")
		}
		dir := "."
		if len(pos) == 3 {
			dir = pos[2]
		}
		return repository.Inspect(cmd, dir, "", "")
	case "sync":
		if flags["--dry-run"] == "" {
			return nil, fmt.Errorf("use dtemplate sync [DIR] --dry-run")
		}
	}
	profile := flags["--profile"]
	if profile != "" {
		if _, ok := project.Profiles[profile]; !ok {
			return nil, fmt.Errorf("unknown profile %s", profile)
		}
	}
	if cmd == "audit" || cmd == "init" || cmd == "sync" {
		return repository.Inspect(cmd, p, profile, flags["--language"])
	}
	if profile == "" {
		profile = "base"
	}
	if cmd == "scaffold" {
		lang := flags["--language"]
		if p == "" || project.Manifests[lang] == "" {
			return nil, fmt.Errorf("use dtemplate scaffold NAME --language rust|go|python|javascript|typescript")
		}
		name, f, err := project.Scaffold(p, lang, profile, flags["--with-skills"] != "")
		if err != nil {
			return nil, err
		}
		return generate(name, f, profile, flags, flags["--dry-run"] == "")
	}
	if cmd == "prompt" || cmd == "schema" || cmd == "example" {
		if p != "" {
			return nil, fmt.Errorf("unexpected argument")
		}
		if cmd == "schema" {
			return Result{"format": 1, "profiles": project.Profiles, "documents": project.Sections, "languages": project.Manifests, "example": assets.Example}, nil
		}
		text := assets.Example
		if cmd == "prompt" {
			text = seed.Prompt(profile)
		}
		return Result{"text": text}, nil
	}
	if cmd != "new" && cmd != "check" {
		return nil, fmt.Errorf("unknown command %s", cmd)
	}
	raw, e := input(p, flags["--non-interactive"] != "" || flags["--json"] != "")
	if e != nil {
		return nil, e
	}
	name, f, e := seed.Plan(raw, profile)
	if e != nil {
		return nil, e
	}
	return generate(name, f, profile, flags, cmd == "new")
}

func generate(name string, f project.Files, profile string, flags map[string]string, write bool) (Result, error) {
	dest := filepath.Join(flags["--into"], name)
	if write || flags["--dry-run"] != "" {
		if err := repository.Preflight(flags["--into"], name); err != nil {
			return nil, err
		}
	}
	if write {
		if e := repository.Create(dest, f); e != nil {
			return nil, e
		}
	}
	r := Result{"directory": dest, "files": project.Keys(f), "created": write, "profile": profile}
	if !write {
		for _, path := range project.Manifests {
			if f[path] != "" {
				r["manifest"] = f[path]
			}
		}
	}
	return r, nil
}
