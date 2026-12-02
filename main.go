package main

import (
	"fmt"
	"io"
	"os"

	"github.com/Programming-ark/singularity/command"
	"github.com/Programming-ark/singularity/command/handoff"
	"github.com/Programming-ark/singularity/command/reflection"
	"github.com/Programming-ark/singularity/command/remote"
	"github.com/Programming-ark/singularity/terminal"
)

func run(args []string, out io.Writer) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		return terminal.Help(out, "singularity", "singularity <command>", terminal.Section{
			Title: "commands",
			Body:  "init        Configure repository governance\ncheckout    Switch logical context\ncommit      Record work in the active reflection\nworkspace   Inspect and reset workspace files\nreflection  Manage reflections\nhandoff     Inspect and review handoffs\nremote      Configure and clone Git remotes\npush        Publish the current configuration snapshot",
		})
	}

	switch args[0] {
	case "init":
		return command.Initialize(args[1:], out)
	case "checkout":
		return command.Checkout(args[1:], out)
	case "commit":
		return command.Commit(args[1:], out)
	case "workspace":
		return command.Workspace(args[1:], out)
	case "reflection":
		return reflection.Run(args[1:], out)
	case "handoff":
		return handoff.Run(args[1:], out)
	case "remote":
		return remote.Run(args[1:], out)
	case "push":
		return command.Push(args[1:], out)
	default:
		return fmt.Errorf("unknown command: %s", args[0])
	}
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		_ = terminal.Notice(os.Stderr, "command failed", terminal.Error, terminal.Section{Body: err.Error(), Tone: terminal.Error})
		os.Exit(1)
	}
}
