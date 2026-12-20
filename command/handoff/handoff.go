package handoff

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/Programming-ark/singularity/singularity"
	"github.com/Programming-ark/singularity/terminal"
	"go.yaml.in/yaml/v3"
)

func Run(args []string, out io.Writer) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		return terminal.Help(out, "handoff", "singularity handoff <remote|publish|receive|diff|reason|show|list|review|approve|reject|cancel|archive>")
	}

	command, remaining := args[0], args[1:]
	switch command {
	case "remote":
		options := flags(command, "", out)
		return withRepository(options, remaining, 0, func(repo *singularity.Reflections) error {
			ids, err := repo.RemoteHandoffs()
			if err != nil {
				return err
			}
			fmt.Fprintf(out, "Published handoffs (%d)\n", len(ids))
			for _, id := range ids {
				fmt.Fprintln(out, id)
			}
			return nil
		})
	case "publish", "receive", "diff":
		options := flags(command, "<id>", out)
		return withRepository(options, remaining, 1, func(repo *singularity.Reflections) error {
			id := options.Arg(0)
			if command == "diff" {
				diff, err := repo.HandoffDiff(id)
				if err != nil {
					return err
				}
				_, err = fmt.Fprintln(out, diff)
				return err
			}
			var err error
			if command == "publish" {
				err = repo.PublishHandoff(id)
			} else {
				err = repo.ReceiveHandoff(id)
			}
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(out, "Handoff %s completed for %s\n", command, id)
			return err
		})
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

func flags(command, usage string, out io.Writer) *terminal.CommandFlags {
	return terminal.Flags(out, "singularity handoff "+command, usage)
}

func withRepository(options *terminal.CommandFlags, args []string, positionals int, run func(*singularity.Reflections) error) error {
	if proceed, err := options.Parse(args); !proceed {
		return err
	}
	if options.NArg() != positionals {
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
