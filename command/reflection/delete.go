package reflection

import (
	"io"

	"github.com/Programming-ark/singularity/singularity"
	"github.com/Programming-ark/singularity/terminal"
)

func deleteReflection(args []string, out io.Writer) error {
	options := flags("delete", "--force --reason <reason> <name-or-id>", out)
	reason := options.String("reason", "", "reason for permanent deletion")
	force := options.Bool("force", false, "confirm permanent deletion")
	return withRepository(options, args, 1, func(repo *singularity.Reflections) error {
		if err := repo.Delete(options.Arg(0), *reason, *force); err != nil {
			return err
		}
		return terminal.Notice(out, "reflection deleted", terminal.Success, terminal.Section{Body: "Reflection  " + options.Arg(0)})
	})
}
