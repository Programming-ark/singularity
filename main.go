package main

import (
	"fmt"
	"io"
	"os"

	"github.com/Programming-ark/singularity/command"
	"github.com/Programming-ark/singularity/command/handoff"
	"github.com/Programming-ark/singularity/command/reflection"
	"github.com/Programming-ark/singularity/command/remote"
	"github.com/Programming-ark/singularity/shell"
	"github.com/Programming-ark/singularity/terminal"
)

func run(args []string, out io.Writer) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		return terminal.Help(out, "singularity", "singularity <command>", terminal.Section{
			Title: "commands",
			Body:  "dashboard   Summarize tasks and handoffs by domain\nanalyze     Suggest domains for an existing Git repository\nsource      Publish or fast-forward project source\nshell       Set up Bash or PowerShell context prompts\nstatus      Show work, ownership and inbox\ninbox       Review incoming and outgoing handoffs\ncheck       Check uncommitted path ownership\nstart       Create and switch to a reflection\nswitch      Alias for checkout\ndiff        Compare with the parent\nfinish      Consolidate committed work\nhistory     List recovery points\nundo        Preview workspace restore (--apply to restore)\ninit        Configure repository governance\ncheckout    Switch logical context\nconfig      View or set the workspace Git author\ncommit      Record work in the active reflection\nworkspace   Inspect and reset workspace files\nreflection  Manage reflections\nhandoff     Inspect and review handoffs\nremote      Configure and clone Git remotes\npush        Publish the current configuration snapshot",
		})
	}

	switch args[0] {
	case "init":
		return command.Initialize(args[1:], out)
	case "dashboard":
		return command.Dashboard(args[1:], out)
	case "analyze":
		return command.Analyze(args[1:], out)
	case "source":
		return command.Source(args[1:], out)
	case "shell":
		return shell.Run(args[1:], out)
	case "status", "check", "inbox", "history":
		return command.Daily(args[0], args[1:], out)
	case "start":
		return command.Start(args[1:], out)
	case "finish":
		return reflection.Run(append([]string{"consolidate"}, args[1:]...), out)
	case "diff":
		return command.Workspace(append([]string{"diff", "--parent"}, args[1:]...), out)
	case "undo":
		return command.Workspace(append([]string{"restore"}, args[1:]...), out)
	case "switch", "checkout":
		return command.Checkout(args[1:], out)
	case "config":
		return command.Config(args[1:], out)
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
