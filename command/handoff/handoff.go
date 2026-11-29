package handoff

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/Programming-ark/singularity/singularity"
	"go.yaml.in/yaml/v3"
)

func Run(args []string, out io.Writer) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		_, err := fmt.Fprintln(out, "Usage: singularity handoff <reason|show|list|review|approve|reject|cancel|archive>")
		return err
	}

	command, remaining := args[0], args[1:]
	switch command {
	case "reason":
		return reason(remaining, out)
	case "show":
		return show(remaining, out)
	case "list":
		return list(remaining, out)
	case "review":
		return review(remaining, out)
	case "approve":
		return changeStatus(command, "Approved", remaining, out)
	case "reject":
		return changeStatus(command, "Rejected", remaining, out)
	case "cancel":
		return changeStatus(command, "Cancelled", remaining, out)
	case "archive":
		return changeStatus(command, "Archived", remaining, out)
	default:
		return fmt.Errorf("unknown handoff subcommand %q", command)
	}
}

func flagsAfterID(args []string) []string {
	if len(args) > 1 && !strings.HasPrefix(args[0], "-") {
		options := append([]string(nil), args[1:]...)
		return append(options, "--", args[0])
	}
	return args
}

func flags(command, usage string, out io.Writer) *flag.FlagSet {
	options := flag.NewFlagSet("singularity handoff "+command, flag.ContinueOnError)
	options.SetOutput(out)
	options.Usage = func() {
		fmt.Fprintf(out, "Usage: singularity handoff %s %s\n", command, usage)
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
	if options.NArg() != positionals {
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
		switch value {
		case "table", "json", "yaml":
			format = value
			return nil
		default:
			return fmt.Errorf("unsupported output %q", value)
		}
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
	return errors.Join(encoder.Encode(value), encoder.Close())
}
