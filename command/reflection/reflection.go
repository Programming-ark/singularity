package reflection

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"

	"github.com/Programming-ark/singularity/singularity"
	"go.yaml.in/yaml/v3"
)

func Run(args []string, out io.Writer) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		_, err := fmt.Fprintln(out, "Usage: singularity reflection <create|show|list|context|archive|delete|consolidate>")
		return err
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

func flags(action, usage string, out io.Writer) *flag.FlagSet {
	options := flag.NewFlagSet("singularity reflection "+action, flag.ContinueOnError)
	options.SetOutput(out)
	options.Usage = func() {
		fmt.Fprintln(out, "Usage: singularity reflection "+action+" "+usage)
		options.PrintDefaults()
	}
	return options
}

func withRepository(options *flag.FlagSet, args []string, positionals int, run func(*singularity.Reflections) error) error {
	if err := options.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if positionals >= 0 && options.NArg() != positionals {
		options.Usage()
		return fmt.Errorf("expected %d positional arguments", positionals)
	}
	repo, err := singularity.OpenReflections(singularity.PolicyPath)
	if err != nil {
		return err
	}
	return run(repo)
}

func outputFlag(options *flag.FlagSet) *string {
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
