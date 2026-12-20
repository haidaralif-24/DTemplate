package main

import (
	_ "embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

//go:embed prompt.md
var prompt string

//go:embed examples/hello.md
var example string

const help = `DTemplate 0.1 • darz
  darz prompt [--profile NAME]     Print an AI prompt
  darz example                     Print a working Rust packet
  darz schema --json               Describe the format and profiles
  darz check [FILE|-]              Preview a packet
  darz new [FILE|-] [--into DIR]   Create a new project
  darz init [DIR] --language LANG  Add missing documents and config
  darz audit [DIR]                 Check documents and manifest
Use --profile base|systems|web|ai|embedded|research.
Use --json --non-interactive for agents. Omitted input reads a pipe
or the macOS clipboard in a terminal. No code or installs run.
`

type Result map[string]any

func read(r io.Reader) (string, error) {
	const limit = 8 << 20
	b, e := io.ReadAll(io.LimitReader(r, limit+1))
	if len(b) > limit {
		return "", fmt.Errorf("input exceeds 8 MiB")
	}
	return string(b), e
}

func readCommand(cmd *exec.Cmd) (string, error) {
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	if err := cmd.Start(); err != nil {
		return "", err
	}
	packet, readErr := read(stdout)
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
		f, e := os.Open(p)
		if e != nil {
			return "", e
		}
		defer f.Close()
		return read(f)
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
	return read(os.Stdin)
}
func writeNew(root *os.Root, p, s string) error {
	if dir := filepath.Dir(p); dir != "." {
		if e := root.MkdirAll(dir, 0755); e != nil {
			return e
		}
	}
	file, e := root.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if e != nil {
		return e
	}
	_, e = file.WriteString(s)
	closeErr := file.Close()
	if e != nil {
		return e
	}
	return closeErr
}
func create(dest string, f Files) error {
	if e := os.Mkdir(dest, 0700); e != nil {
		return e
	}
	root, e := os.OpenRoot(dest)
	if e != nil {
		return e
	}
	defer root.Close()
	for _, p := range keys(f) {
		if e = writeNew(root, p, f[p]); e != nil {
			return fmt.Errorf("partial project at %s: %w", dest, e)
		}
	}
	return nil
}
func repo(cmd, dir, profile, lang string) (Result, error) {
	if dir == "" {
		dir = "."
	}
	root, e := os.OpenRoot(dir)
	if e != nil {
		return nil, e
	}
	defer root.Close()
	c := Config{1, profile, lang, nil}
	b, e := root.ReadFile("darz.json")
	existing := e == nil
	if existing {
		if e = strict(string(b), &c); e != nil {
			return nil, e
		}
		if profile != "" && profile != c.Profile || lang != "" && lang != c.Language {
			return nil, fmt.Errorf("flags conflict with darz.json")
		}
	} else if !os.IsNotExist(e) {
		return nil, e
	} else if c.Profile == "" {
		c.Profile = "base"
	}
	if c.Language == "" && !existing {
		for _, l := range []string{"go", "rust", "python", "javascript"} {
			st, err := root.Stat(manifests[l])
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return nil, err
			}
			if !st.Mode().IsRegular() {
				continue
			}
			if c.Language != "" {
				return nil, fmt.Errorf("multiple manifests; specify --language")
			}
			c.Language = l
		}
		if c.Language == "" {
			return nil, fmt.Errorf("no recognized manifest file; specify --language")
		}
	}
	paths, e := docs(c)
	if e != nil {
		return nil, e
	}
	type template struct{ path, body string }
	var pending []template
	issues := []string{}
	if cmd == "init" && !existing {
		pending = append(pending, template{"darz.json", pretty(c)})
	}
	for _, p := range paths {
		b, err := root.ReadFile(p)
		if os.IsNotExist(err) && cmd == "init" {
			body := "# " + strings.TrimSuffix(p, ".md") + "\n"
			for _, h := range sections[p] {
				body += "\n## " + h + "\n\nTODO(darz) Write the " + h + " section.\n"
			}
			if len(sections[p]) == 0 {
				body += "\nTODO(darz) Describe " + p + ".\n"
			}
			pending = append(pending, template{p, body})
			b = []byte(body)
		} else if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		issues = append(issues, docIssues(p, string(b))...)
	}
	changes := []string{}
	for _, file := range pending {
		if e = writeNew(root, file.path, file.body); e != nil {
			return nil, e
		}
		changes = append(changes, file.path)
	}
	p := manifests[c.Language]
	if st, err := root.Stat(p); err != nil || !st.Mode().IsRegular() || st.Size() == 0 {
		issues = append(issues, "missing or empty "+p)
	}
	return Result{"config": c, "files_created": changes, "issues": issues, "directory": dir}, nil
}
func parseArgs(args []string) ([]string, map[string]string, error) {
	flags := map[string]string{}
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch a {
		case "--json", "--non-interactive":
			flags[a] = "1"
		case "--profile", "--into", "--language":
			i++
			if i >= len(args) || strings.HasPrefix(args[i], "--") {
				return nil, nil, fmt.Errorf("missing value for %s", a)
			}
			flags[a] = args[i]
		default:
			if strings.HasPrefix(a, "-") && a != "-" {
				return nil, nil, fmt.Errorf("unknown flag %s", a)
			}
			pos = append(pos, a)
		}
	}
	if len(pos) < 1 || len(pos) > 2 {
		return nil, nil, fmt.Errorf("expected command and optional path")
	}
	return pos, flags, nil
}

func run(pos []string, flags map[string]string) (Result, error) {
	cmd := pos[0]
	p := ""
	if len(pos) == 2 {
		p = pos[1]
	}
	profile := flags["--profile"]
	if profile != "" {
		if _, ok := profiles[profile]; !ok {
			return nil, fmt.Errorf("unknown profile %s", profile)
		}
	}
	if cmd == "audit" || cmd == "init" {
		if flags["--into"] != "" {
			return nil, fmt.Errorf("use directory argument")
		}
		return repo(cmd, p, profile, flags["--language"])
	}
	if profile == "" {
		profile = "base"
	}
	if flags["--language"] != "" {
		return nil, fmt.Errorf("set language in PROJECT")
	}
	if cmd == "prompt" || cmd == "schema" || cmd == "example" {
		if p != "" {
			return nil, fmt.Errorf("unexpected argument")
		}
		if cmd == "schema" {
			return Result{"format": 1, "profiles": profiles, "documents": sections, "languages": manifests, "example": example}, nil
		}
		text := example
		if cmd == "prompt" {
			text = prompt
			if profile != "base" {
				text = strings.Replace(text, "Project brief:", "Also include separate blocks for "+strings.Join(profiles[profile], ", ")+".\n\nProject brief:", 1)
			}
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
	name, f, e := plan(raw, profile)
	if e != nil {
		return nil, e
	}
	dest := filepath.Join(flags["--into"], name)
	if cmd == "new" {
		if e = create(dest, f); e != nil {
			return nil, e
		}
	}
	r := Result{"directory": dest, "files": keys(f), "created": cmd == "new", "profile": profile}
	if cmd == "check" {
		for _, path := range manifests {
			if f[path] != "" {
				r["manifest"] = f[path]
			}
		}
	}
	return r, nil
}
func main() {
	args := os.Args[1:]
	if len(args) == 0 || slices.Contains(args, "--help") || args[0] == "help" {
		fmt.Print(help)
		return
	}
	pos, flags, e := parseArgs(args)
	var r Result
	if e == nil {
		r, e = run(pos, flags)
	}
	code := 0
	if e != nil {
		r = Result{"error": e.Error()}
		code = 2
	} else if issues, _ := r["issues"].([]string); pos[0] == "audit" && len(issues) > 0 {
		code = 1
	}
	r["success"] = code == 0
	if slices.Contains(args, "--json") {
		fmt.Print(pretty(r))
	} else if e != nil {
		fmt.Fprintln(os.Stderr, "darz:", e)
	} else if text, ok := r["text"]; ok {
		fmt.Print(text)
	} else if dir, ok := r["directory"]; ok {
		label := "Preview"
		if r["created"] == true {
			label = "Created"
		} else if r["config"] != nil {
			label = "Repository"
		}
		fmt.Println(label, dir)
		for _, k := range []string{"files", "files_created", "issues"} {
			if ss, ok := r[k].([]string); ok {
				for _, v := range ss {
					fmt.Println(" ", k, v)
				}
			}
		}
		if r["manifest"] != nil {
			fmt.Print(r["manifest"])
		}
	} else {
		fmt.Print(pretty(r))
	}
	os.Exit(code)
}
