package reflection

import (
	"fmt"
	"io"

	"github.com/Programming-ark/singularity/singularity"
)

func deleteReflection(args []string, out io.Writer) error {
	options := flags("delete", "--force --reason <reason> <name-or-id>", out)
	reason := options.String("reason", "", "reason for permanent deletion")
	force := options.Bool("force", false, "confirm permanent deletion")
	return withRepository(options, args, 1, func(repo *singularity.Reflections) error {
		if err := repo.Delete(options.Arg(0), *reason, *force); err != nil {
			return err
		}
		_, err := fmt.Fprintf(out, "Deleted reflection %s\n", options.Arg(0))
		return err
	})
}
