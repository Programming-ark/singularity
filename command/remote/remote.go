package remote

import (
	"fmt"
	"io"

	"github.com/Programming-ark/singularity/singularity"
	"github.com/Programming-ark/singularity/terminal"
)

func Run(args []string, out io.Writer) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		return terminal.Help(out, "remote", "singularity remote <set-origin|show|clone>")
	}
	var usage string
	switch args[0] {
	case "set-origin":
		usage = "<url>"
	case "show":
	case "clone":
		usage = "[<url> [<directory>]]"
	default:
		return fmt.Errorf("unknown remote subcommand %q", args[0])
	}
	options := terminal.Flags(out, "singularity remote "+args[0], usage)
	if proceed, err := options.Parse(args[1:]); !proceed {
		return err
	}

	switch args[0] {
	case "set-origin":
		if options.NArg() != 1 {
			break
		}
		if err := singularity.SetOrigin(singularity.PolicyPath, options.Arg(0)); err != nil {
			return err
		}
		return terminal.Notice(out, "origin configured", terminal.Success)
	case "show":
		if options.NArg() != 0 {
			break
		}
		origin, err := singularity.Origin(singularity.PolicyPath)
		if err != nil {
			return err
		}
		return terminal.Document(out, "remote", terminal.Section{Body: "Origin  " + origin + "\nConfiguration branch  " + singularity.ConfigBranch})
	case "clone":
		if options.NArg() > 2 {
			break
		}
		origin := options.Arg(0)
		if options.NArg() == 0 {
			var err error
			origin, err = singularity.Origin(singularity.PolicyPath)
			if err != nil {
				return err
			}
		}
		destination, err := singularity.CloneRemote(origin, options.Arg(1))
		if err != nil {
			return err
		}
		return terminal.Notice(out, "remote cloned", terminal.Success, terminal.Section{Body: "Workspace  " + destination})
	}
	return fmt.Errorf("usage: %s", options.UsageLine())
}
