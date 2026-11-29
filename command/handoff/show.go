package handoff

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/Programming-ark/singularity/singularity"
	"github.com/Programming-ark/singularity/terminal"
)

func show(args []string, out io.Writer) error {
	options := flags("show", "[--output <format>] <id>", out)
	format := outputFlag(options)
	return withRepository(options, args, 1, func(repo *singularity.Reflections) error {
		record, err := repo.ShowHandoff(options.Arg(0))
		if err != nil {
			return err
		}
		if *format != "table" {
			return writeOutput(out, *format, record)
		}
		return document(out, record)
	})
}

func document(out io.Writer, record singularity.Handoff) error {
	sections := []terminal.Section{
		{Body: fmt.Sprintf("ID                  %s\nSource              %s (%s)\nTarget domain       %s\nResolution context  %s\nCreated             %s",
			record.ID, record.Source, record.SourceDomain, record.TargetDomain, record.ResolutionContext, record.CreatedAt.Format(time.RFC3339))},
		{Title: "status", Body: record.Status, Tone: terminal.StatusTone(record.Status)},
		{Title: "changed paths", Body: strings.Join(record.Paths, "\n")},
	}
	if record.Reason != "" {
		sections = append(sections, terminal.Section{Title: "initial reason", Body: record.Reason})
	}
	if len(record.Reviews) > 0 {
		var reviews []string
		for _, review := range record.Reviews {
			reviews = append(reviews, fmt.Sprintf("%s  %s\n%s", review.Reviewer, review.At.Format(time.RFC3339), review.Notes))
		}
		sections = append(sections, terminal.Section{Title: "reviews", Body: strings.Join(reviews, "\n\n")})
	}
	if record.Decision != nil {
		body := fmt.Sprintf("%s  %s\n%s", record.Decision.Outcome, record.Decision.At.Format(time.RFC3339), record.Decision.Reason)
		if record.Decision.Reviewer != "" {
			body += fmt.Sprintf("\nReviewer  %s\nContext   %s (%s)\nPolicy    %s",
				record.Decision.Reviewer, record.Decision.ResolutionContext, record.Decision.ContextCommit, record.Decision.PolicyRevision)
		}
		sections = append(sections, terminal.Section{Title: "decision",
			Body: body,
			Tone: terminal.StatusTone(record.Decision.Outcome)})
	}
	if len(record.History) > 0 {
		var history strings.Builder
		for _, event := range record.History {
			fmt.Fprintf(&history, "%s  %s", event.At.Format(time.RFC3339), event.Status)
			if event.Reason != "" {
				fmt.Fprintf(&history, "  %s", event.Reason)
			}
			history.WriteByte('\n')
		}
		sections = append(sections, terminal.Section{Title: "history", Body: strings.TrimSuffix(history.String(), "\n")})
	}
	return terminal.Document(out, "handoff", sections...)
}
