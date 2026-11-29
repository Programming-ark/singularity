package reflection

import (
	"fmt"
	"io"

	"github.com/Programming-ark/singularity/singularity"
	"github.com/Programming-ark/singularity/terminal"
)

func contextCommand(args []string, out io.Writer) error {
	options := flags("context", "[name-or-id]", out)
	return withRepository(options, args, -1, func(repo *singularity.Reflections) error {
		var record singularity.Reflection
		var err error
		switch options.NArg() {
		case 0:
			record, err = repo.CurrentReflection()
		case 1:
			record, err = repo.SelectReflection(options.Arg(0))
		default:
			options.Usage()
			return fmt.Errorf("expected at most one reflection name or ID")
		}
		if err != nil {
			return err
		}
		return terminal.Document(out, "reflection context", terminal.Section{
			Body: fmt.Sprintf("Reflection  %s\nDomain      %s\nParent      %s", record.Name, record.Domain, record.Parent),
		})
	})
}
