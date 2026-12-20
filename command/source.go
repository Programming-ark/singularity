package command

import (
	"fmt"
	"github.com/Programming-ark/singularity/singularity"
	"io"
)

func Source(args []string, out io.Writer) error {
	const usage = "singularity source <push|pull|update> <context>"
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		_, err := fmt.Fprintln(out, usage)
		return err
	}
	if len(args) != 2 {
		return fmt.Errorf("usage: %s", usage)
	}
	repo, err := singularity.OpenReflections(singularity.PolicyPath)
	if err != nil {
		return err
	}
	if err = repo.SyncSource(args[0], args[1]); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Source %s completed for %s\n", args[0], args[1])
	return err
}
