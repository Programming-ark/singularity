package command

import (
	"fmt"
	"io"

	"github.com/Programming-ark/singularity/singularity"
	"github.com/Programming-ark/singularity/terminal"
)

func Commit(args []string, out io.Writer) error {
	options := terminal.Flags(out, "singularity commit", "-m <message>")
	message := options.String("m", "", "commit message")
	if proceed, err := options.Parse(args); !proceed {
		return err
	}
	if options.NArg() != 0 {
		return fmt.Errorf("usage: %s", options.UsageLine())
	}
	repo, err := singularity.OpenReflections(singularity.PolicyPath)
	if err != nil {
		return err
	}
	result, err := repo.CommitWorkspace(*message)
	if err != nil {
		return err
	}
	return terminal.Notice(out, "workspace committed", terminal.Success,
		terminal.Section{Body: fmt.Sprintf("Reflection  %s\nCommit      %s", result.Reflection, result.Hash)})
}
