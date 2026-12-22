package cli

import (
	"dtemplate/internal/project"
	"fmt"
	"os"
	"slices"
)

func Main() {
	args := os.Args[1:]
	if len(args) == 0 || slices.Contains(args, "--help") {
		if slices.Contains(args, "--json") {
			fmt.Print(project.Pretty(Result{"success": true, "text": help}))
		} else {
			fmt.Print(help)
		}
		return
	}
	pos, flags, e := ParseArgs(args)
	var r Result
	if e == nil {
		r, e = Run(pos, flags)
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
		fmt.Print(project.Pretty(r))
	} else if e != nil {
		fmt.Fprintln(os.Stderr, "dtemplate:", e)
	} else if text, ok := r["text"]; ok {
		fmt.Print(text)
	} else if dir, ok := r["directory"]; ok {
		label := "Preview"
		if r["created"] == true {
			label = "Created"
		} else if r["config"] != nil {
			label = "Repository"
		}
		if pos[0] == "sync" {
			label = "Preview"
		}
		fmt.Println(label, dir)
		if states, ok := r["skills"].(map[string]string); ok {
			for _, name := range project.Keys(states) {
				fmt.Println(" ", name, states[name])
			}
		}
		if issues, ok := r["issues"].([]string); ok && len(issues) == 0 {
			fmt.Println("  No structural issues.")
		}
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
		fmt.Print(project.Pretty(r))
	}
	os.Exit(code)
}
