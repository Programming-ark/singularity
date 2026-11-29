package reflection

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"

	"github.com/Programming-ark/singularity/singularity"
	"github.com/Programming-ark/singularity/terminal"
	"go.yaml.in/yaml/v3"
)

func Run(args []string, out io.Writer) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		return terminal.Help(out, "reflection", "singularity reflection <create|show|list|context|archive|delete|consolidate>")
	}
	switch args[0] {
	case "create":
		return create(args[1:], out)
	case "show":
		return show(args[1:], out)
	case "list":
		return list(args[1:], out)
	case "archive":
		return archive(args[1:], out)
	case "delete":
		return deleteReflection(args[1:], out)
	case "consolidate":
		return consolidate(args[1:], out)
	case "context":
		return contextCommand(args[1:], out)
	default:
		return fmt.Errorf("unknown reflection subcommand %q", args[0])
	}
}

func flags(action, usage string, out io.Writer) *terminal.CommandFlags {
	return terminal.Flags(out, "singularity reflection "+action, usage)
}

func withRepository(options *terminal.CommandFlags, args []string, positionals int, run func(*singularity.Reflections) error) error {
	if proceed, err := options.Parse(args); !proceed {
		return err
	}
	if positionals >= 0 && options.NArg() != positionals {
		return fmt.Errorf("usage: %s", options.UsageLine())
	}
	repo, err := singularity.OpenReflections(singularity.PolicyPath)
	if err != nil {
		return err
	}
	return run(repo)
}

func outputFlag(options *terminal.CommandFlags) *string {
	format := "table"
	options.Func("output", "table, json, or yaml", func(value string) error {
		if !slices.Contains([]string{"table", "json", "yaml"}, value) {
			return fmt.Errorf("unsupported output %q", value)
		}
		format = value
		return nil
	})
	return &format
}

func writeOutput(out io.Writer, format string, value any) error {
	if format == "json" {
		encoder := json.NewEncoder(out)
		encoder.SetIndent("", "  ")
		return encoder.Encode(value)
	}
	encoder := yaml.NewEncoder(out)
	defer encoder.Close()
	return encoder.Encode(value)
}
