package command

import (
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"

	sg "github.com/Programming-ark/singularity/singularity"
	"github.com/Programming-ark/singularity/terminal"
)

type domainSummary struct {
	Domain    string `json:"domain"`
	Active    int    `json:"active_reflections"`
	Incoming  int    `json:"pending_in"`
	Outgoing  int    `json:"pending_out"`
	Rejected  int    `json:"rejected"`
	Approved  int    `json:"approved"`
	Completed int    `json:"completed"`
}

// Dashboard groups requests by the owning domain, including delegated reviews.
func Dashboard(args []string, out io.Writer) error {
	options := terminal.Flags(out, "singularity dashboard", "[--json]")
	asJSON := options.Bool("json", false, "machine-readable domain totals")
	if proceed, err := options.Parse(args); !proceed {
		return err
	}
	if options.NArg() != 0 {
		return fmt.Errorf("usage: singularity dashboard [--json]")
	}
	path, err := sg.DiscoverPolicy()
	if err != nil {
		return err
	}
	repo, err := sg.OpenReflections(path)
	if err != nil {
		return err
	}
	domains := repo.Domains()
	rows := make([]domainSummary, len(domains))
	byName := map[string]*domainSummary{}
	for i, name := range domains {
		rows[i].Domain = name
		byName[name] = &rows[i]
	}
	tasks, err := repo.List()
	if err != nil {
		return err
	}
	for _, task := range tasks {
		if row := byName[task.Domain]; row != nil && task.Status == "Active" {
			row.Active++
		}
	}
	items, err := repo.ListHandoffs()
	if err != nil {
		return err
	}
	for _, h := range items {
		if target := byName[h.TargetDomain]; target != nil && h.Status == "Pending" {
			target.Incoming++
		}
		if source := byName[h.SourceDomain]; source != nil {
			switch h.Status {
			case "Pending":
				source.Outgoing++
			case "Approved":
				source.Approved++
			case "Rejected":
				source.Rejected++
			case "Completed":
				source.Completed++
			}
		}
	}
	if *asJSON {
		return json.NewEncoder(out).Encode(rows)
	}
	table := tabwriter.NewWriter(out, 0, 0, 3, ' ', 0)
	fmt.Fprintln(table, "DOMAIN\tACTIVE TASKS\tIN\tOUT\tAPPROVED\tREJECTED\tCOMPLETED")
	for _, row := range rows {
		fmt.Fprintf(table, "%s\t%d\t%d\t%d\t%d\t%d\t%d\n", row.Domain, row.Active, row.Incoming, row.Outgoing, row.Approved, row.Rejected, row.Completed)
	}
	return table.Flush()
}
