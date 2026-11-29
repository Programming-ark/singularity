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
	options := flags("consolidate", "[--handoff-mode wait|split]", out)
	mode := options.String("handoff-mode", string(singularity.HandoffWait), "wait for all approvals or split out in-domain changes")
	return withRepository(options, args, 0, func(repo *singularity.Reflections) error {
		result, err := repo.Consolidate(singularity.HandoffMode(*mode))
		if err != nil {
			return err
		}
		status := "already up to date"
		checks := "[x] parent context found\n[x] lineage validated"
		if result.Changed {
			status = "completed"
			checks += "\n[x] ownership validated\n[x] parent fast-forwarded"
		}
		sections := []terminal.Section{{Body: fmt.Sprintf("Source  %s\nTarget  %s", result.Source, result.Target)}}
		var blocked error
		if result.Blocked {
			status = "blocked"
			checks += "\n[ ] all required handoffs approved"
			blocked = fmt.Errorf("consolidation blocked until all required handoffs are approved")
			if result.Rejected {
				status = "rejected"
				blocked = fmt.Errorf("consolidation rejected by a required handoff decision")
			}
			if result.Partial {
				status = "in-domain changes applied; handoffs pending"
				if result.Rejected {
					status = "in-domain changes applied; cross-domain changes rejected"
				}
				blocked = nil
			}
		} else if len(result.Handoffs) > 0 {
			checks += "\n[x] all required handoffs approved"
		}
		sections = append(sections, terminal.Section{Title: "verification", Body: checks})
		if len(result.Handoffs) > 0 {
			sections = append(sections, terminal.Section{Title: "handoffs", Body: handoffSummary(result.Handoffs)})
		}
		tone := terminal.StatusTone(status)
		if result.Partial && result.Blocked {
			tone = terminal.Warning
		}
		sections = append(sections, terminal.Section{Title: "result", Body: "Status  " + status, Tone: tone})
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
