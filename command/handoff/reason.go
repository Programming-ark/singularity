package handoff

import (
	"io"

	"github.com/Programming-ark/singularity/singularity"
)

func reason(args []string, out io.Writer) error {
	options := flags("reason", "<id> <reason>", out)
	return withRepository(options, args, 2, func(repo *singularity.Reflections) error {
		record, err := repo.SetHandoffReason(options.Arg(0), options.Arg(1))
		if err != nil {
			return err
		}
		return document(out, record)
	})
}
