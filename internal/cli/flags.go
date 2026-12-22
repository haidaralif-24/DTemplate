package cli

import (
	"fmt"
	"strings"
)

func ParseArgs(args []string) ([]string, map[string]string, error) {
	flags := map[string]string{}
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "" {
			return nil, nil, fmt.Errorf("empty argument")
		}
		if flags[a] != "" {
			return nil, nil, fmt.Errorf("duplicate flag %s", a)
		}
		switch a {
		case "--json", "--non-interactive", "--dry-run", "--with-skills":
			flags[a] = "1"
		case "--profile", "--into", "--language":
			i++
			if i >= len(args) || args[i] == "" || strings.HasPrefix(args[i], "--") {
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
	if len(pos) < 1 || len(pos) > 2 && !(pos[0] == "skills" && len(pos) == 3) {
		return nil, nil, fmt.Errorf("expected command and optional path")
	}
	return pos, flags, nil
}

func completion(shell string) (Result, error) {
	const commands = "tui scaffold init audit check new prompt example schema skills sync version doctor completion help"
	var script string
	switch shell {
	case "bash":
		script = "complete -W '" + commands + "' dtemplate"
	case "zsh":
		script = "compdef '_arguments \"1:command:(" + commands + ")\"' dtemplate"
	case "fish":
		script = "complete -c dtemplate -n '__fish_use_subcommand' -a '" + commands + "'"
	default:
		return nil, fmt.Errorf("use dtemplate completion bash|zsh|fish")
	}
	return Result{"text": script + "\n"}, nil
}
