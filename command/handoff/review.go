package handoff

import (
	"fmt"
	"io"
	"strings"

	"github.com/Programming-ark/singularity/singularity"
	"github.com/Programming-ark/singularity/terminal"
	"github.com/charmbracelet/huh"
)

func review(args []string, out io.Writer) error {
	options := flags("review", "<id> [--reviewer <name> --notes <notes>]", out)
	reviewer := options.String("reviewer", "", "reviewer name")
	notes := options.String("notes", "", "analysis and review notes")
	return withRepository(options, flagsAfterID(args), 1, func(repo *singularity.Reflections) error {
		id := options.Arg(0)
		if _, err := repo.ShowHandoff(id); err != nil {
			return err
		}
		if options.NFlag() == 0 {
			required := func(value string) error {
				if strings.TrimSpace(value) == "" {
					return fmt.Errorf("a value is required")
				}
				return nil
			}
			if err := huh.NewForm(
				huh.NewGroup(huh.NewInput().Title("Reviewer").Value(reviewer).Validate(required)),
				huh.NewGroup(huh.NewText().Title("Review notes").Value(notes).Validate(required)),
			).WithOutput(out).WithTheme(terminal.PromptTheme()).Run(); err != nil {
				return err
			}
		}
		record, err := repo.AddHandoffReview(id, *reviewer, *notes)
		if err != nil {
			return err
		}
		return document(out, record)
	})
}

func changeStatus(action, status string, args []string, out io.Writer) error {
	usage := "<id> [--reason <reason>]"
	if action == "approve" || action == "reject" {
		usage = "<id> --reason <reason>"
	}
	options := flags(action, usage, out)
	reason := options.String("reason", "", "reason for the decision")
	return withRepository(options, flagsAfterID(args), 1, func(repo *singularity.Reflections) error {
		record, err := repo.ChangeHandoffStatus(options.Arg(0), status, *reason)
		if err != nil {
			return err
		}
		return document(out, record)
	})
}
