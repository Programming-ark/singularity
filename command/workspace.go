package command

import (
	"fmt"
	"io"
	"strings"

	"github.com/Programming-ark/singularity/singularity"
	"github.com/Programming-ark/singularity/terminal"
)

func Workspace(args []string, out io.Writer) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		return terminal.Help(out, "workspace", "singularity workspace <status|diff|reset|restore>")
	}
	action := args[0]
	var usage string
	switch action {
	case "status":
	case "diff":
		usage = "--parent"
	case "reset":
		usage = "(--untracked | --tracked) [--apply]"
	case "restore":
		usage = "[--apply]"
	default:
		return fmt.Errorf("unknown workspace subcommand %q", action)
	}
	options := terminal.Flags(out, "singularity workspace "+action, usage)
	var point int
	var parent, untracked, tracked, apply bool
	switch action {
	case "diff":
		options.BoolVar(&parent, "parent", false, "compare the workspace with the parent commit")
	case "reset":
		options.BoolVar(&untracked, "untracked", false, "reset untracked files against the parent")
		options.BoolVar(&tracked, "tracked", false, "restore tracked files from the current reflection commit")
		options.BoolVar(&apply, "apply", false, "apply the change after saving a recovery snapshot")
	case "restore":
		options.IntVar(&point, "snapshot", 0, "number from singularity history")
		options.BoolVar(&apply, "apply", false, "apply the saved snapshot")
	}
	if proceed, err := options.Parse(args[1:]); !proceed {
		return err
	}
	if options.NArg() != 0 || (action == "reset" && untracked == tracked) || (action == "diff" && !parent) {
		return fmt.Errorf("usage: %s", options.UsageLine())
	}
	repo, err := singularity.OpenReflections(singularity.PolicyPath)
	if err != nil {
		return err
	}
	if action == "diff" {
		diff, err := repo.WorkspaceDiffParent()
		if err != nil {
			return err
		}
		if diff == "" {
			return terminal.Document(out, "workspace diff", terminal.Section{Body: "No differences from the parent."})
		}
		_, err = fmt.Fprintln(out, diff)
		return err
	}

	var changes []singularity.WorkspaceChange
	details := ""
	switch action {
	case "status":
		changes, err = repo.WorkspaceStatus()
	case "reset":
		mode := singularity.ResetUntracked
		if tracked {
			mode = singularity.ResetTracked
		}
		changes, err = repo.ResetWorkspace(mode, apply)
		details = "Recovery snapshot saved before reset."
	case "restore":
		changes, err = repo.RestorePoint(point, apply)
		details = "Saved workspace restored."
	}
	if err != nil {
		return err
	}
	if len(changes) == 0 {
		return terminal.Document(out, "workspace "+action, terminal.Section{Body: "No changes."})
	}
	var rows []string
	for _, change := range changes {
		rows = append(rows, fmt.Sprintf("%-10s %q", change.Action, change.Path))
	}
	sections := []terminal.Section{{Title: "paths", Body: strings.Join(rows, "\n")}}
	tone := terminal.Active
	if action != "status" {
		if !apply {
			details = "Preview only. Add --apply to make these changes."
			tone = terminal.Warning
		} else {
			tone = terminal.Success
		}
		sections = append(sections, terminal.Section{Title: "result", Body: details, Tone: tone})
	}
	return terminal.Notice(out, "workspace "+action, tone, sections...)
}
