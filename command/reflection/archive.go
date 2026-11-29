package reflection

import (
	"fmt"
	"io"

	"github.com/Programming-ark/singularity/singularity"
)

func archive(args []string, out io.Writer) error {
	options := flags("archive", "[--reason <reason>] [--force] <name-or-id>", out)
	reason := options.String("reason", "", "reason for archiving")
	force := options.Bool("force", false, "allow archiving a blocked reflection")
	return withRepository(options, args, 1, func(repo *singularity.Reflections) error {
		if err := repo.Archive(options.Arg(0), *reason, *force); err != nil {
			return err
		}
		_, err := fmt.Fprintf(out, "Archived reflection %s\n", options.Arg(0))
		return err
	})
}
