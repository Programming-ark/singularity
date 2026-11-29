package handoff

import (
	"io"

	"github.com/Programming-ark/singularity/singularity"
)

func review(action, status string, args []string, out io.Writer) error {
	options := flags(action, "[--reason <reason>] <id>", out)
	reason := options.String("reason", "", "reason for the decision")
	return withRepository(options, args, 1, func(repo *singularity.Reflections) error {
		record, err := repo.ReviewHandoff(options.Arg(0), status, *reason)
		if err != nil {
			return err
		}
		return document(out, record)
	})
}
