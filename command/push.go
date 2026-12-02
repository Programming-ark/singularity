package command

import (
	"fmt"
	"io"

	"github.com/Programming-ark/singularity/singularity"
	"github.com/Programming-ark/singularity/terminal"
)

func Push(args []string, out io.Writer) error {
	options := terminal.Flags(out, "singularity push", "")
	if proceed, err := options.Parse(args); !proceed {
		return err
	}
	if options.NArg() != 0 {
		return fmt.Errorf("usage: %s", options.UsageLine())
	}
	if err := singularity.PushRemoteConfig(singularity.PolicyPath); err != nil {
		return err
	}
	return terminal.Notice(out, "configuration snapshot published", terminal.Success,
		terminal.Section{Body: "Branch  " + singularity.ConfigBranch})
}
