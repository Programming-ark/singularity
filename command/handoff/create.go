package handoff

import (
	"io"

	"github.com/Programming-ark/singularity/singularity"
)

func create(args []string, out io.Writer) error {
	options := flags("create", "[--reason <reason>] <target-domain>", out)
	reason := options.String("reason", "", "why this work needs a handoff")
	return withRepository(options, args, 1, func(repo *singularity.Reflections) error {
		record, err := repo.CreateHandoff(options.Arg(0), *reason)
		if err != nil {
			return err
		}
		return document(out, record)
	})
}
