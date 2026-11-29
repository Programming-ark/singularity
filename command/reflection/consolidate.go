package reflection

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/Programming-ark/singularity/singularity"
	"github.com/Programming-ark/singularity/terminal"
)

func consolidate(args []string, out io.Writer) error {
	options := flags("consolidate", "", out)
	return withRepository(options, args, 0, func(repo *singularity.Reflections) error {
		result, err := repo.Consolidate()
		if err != nil {
			return err
		}
		status := "already up to date"
		checks := "[x] parent context found\n[x] lineage validated"
		if result.Changed {
			status = "completed"
			checks += "\n[x] ownership validated\n[x] parent fast-forwarded"
		}
		sections := []terminal.Section{
			terminal.Section{Body: fmt.Sprintf("Source  %s\nTarget  %s", result.Source, result.Target)},
		}
		var blocked error
		if len(result.Handoffs) > 0 {
			status = "blocked"
			checks += "\n[ ] cross-domain work requires handoff"
			sections = append(sections, terminal.Section{Title: "verification", Body: checks},
				terminal.Section{Title: "handoffs", Body: handoffSummary(result.Handoffs)})
			blocked = fmt.Errorf("consolidation blocked by cross-domain changes")
		} else {
			sections = append(sections, terminal.Section{Title: "verification", Body: checks})
		}
		sections = append(sections, terminal.Section{Title: "result", Body: "Status  " + status, Tone: terminal.StatusTone(status)})
		return errors.Join(terminal.Document(out, "consolidation", sections...), blocked)
	})
}

func handoffSummary(records []singularity.Handoff) string {
	if len(records) == 0 {
		return "None"
	}
	var lines []string
	for _, record := range records {
		lines = append(lines, fmt.Sprintf("%s  %s → %s  %s", record.ID, record.SourceDomain, record.TargetDomain, record.Status),
			"  "+strings.Join(record.Paths, ", "))
	}
	return strings.Join(lines, "\n")
}
