package reflection

import (
	"io"

	"github.com/Programming-ark/singularity/singularity"
	"github.com/Programming-ark/singularity/terminal"
)

func archive(args []string, out io.Writer) error {
	options := flags("archive", "[--reason <reason>] [--force] <name-or-id>", out)
	reason := options.String("reason", "", "reason for archiving")
	force := options.Bool("force", false, "allow archiving a blocked reflection or one with pending handoffs")
	return withRepository(options, args, 1, func(repo *singularity.Reflections) error {
		if err := repo.Archive(options.Arg(0), *reason, *force); err != nil {
			return err
		}
		return terminal.Notice(out, "reflection archived", terminal.Success, terminal.Section{Body: "Reflection  " + options.Arg(0)})
	})
}
