package command

import (
	"fmt"
	"io"

	"github.com/Programming-ark/singularity/singularity"
	"github.com/Programming-ark/singularity/terminal"
)

func Checkout(args []string, out io.Writer) error {
	const usage = "Usage: singularity checkout <context-name-or-reflection-id>"
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		_, err := fmt.Fprintln(out, usage)
		return err
	}
	if len(args) != 1 {
		return fmt.Errorf("%s", usage)
	}
	repo, err := singularity.OpenReflections(singularity.PolicyPath)
	if err != nil {
		return err
	}
	result, err := repo.Checkout(args[0])
	if err != nil {
		return err
	}
	sections := []terminal.Section{{Body: "Active context  " + result.To}}
	if result.Saved {
		sections = append(sections, terminal.Section{Body: "Saved workspace for " + result.From})
	}
	if result.Restored {
		sections = append(sections, terminal.Section{Body: "Restored workspace for " + result.To})
	}
	return terminal.Document(out, "workspace checkout", sections...)
}
