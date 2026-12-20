package command

import (
	"fmt"
	"io"

	"github.com/Programming-ark/singularity/singularity"
	"github.com/Programming-ark/singularity/terminal"
)

func Analyze(args []string, out io.Writer) error {
	options := terminal.Flags(out, "singularity analyze", "[--create <destination>]")
	destination := options.String("create", "", "create a separate workspace from the current Git branch")
	if proceed, err := options.Parse(args); !proceed {
		return err
	}
	if options.NArg() != 0 {
		return fmt.Errorf("usage: singularity analyze [--create <destination>]")
	}
	report, err := singularity.Analyze(*destination)
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(out, report)
	return err
}
