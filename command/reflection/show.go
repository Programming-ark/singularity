package reflection

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/Programming-ark/singularity/singularity"
)

type lineage struct {
	Children []string `json:"children" yaml:"children"`
	Ancestry []string `json:"ancestry" yaml:"ancestry"`
}

type details struct {
	singularity.Reflection `yaml:",inline"`
	Lineage                *lineage `json:"lineage,omitempty" yaml:"lineage,omitempty"`
	Snapshot               string   `json:"snapshot,omitempty" yaml:"snapshot,omitempty"`
	Handoffs               string   `json:"handoffs,omitempty" yaml:"handoffs,omitempty"`
}

func show(args []string, out io.Writer) error {
	options := flags("show", "[options] <name-or-id>", out)
	format := outputFlag(options)
	showLineage := options.Bool("lineage", false, "include children and ancestry")
	snapshot := options.Bool("snapshot", false, "include snapshot metadata")
	handoffs := options.Bool("handoffs", false, "include handoff relationships")
	return withRepository(options, args, 1, func(repo *singularity.Reflections) error {
		record, err := repo.Show(options.Arg(0))
		if err != nil {
			return err
		}
		result := details{Reflection: record}
		if *showLineage {
			records, err := repo.List()
			if err != nil {
				return err
			}
			result.Lineage = describeLineage(record, records)
		}
		if *snapshot {
			result.Snapshot = "Unavailable"
		}
		if *handoffs {
			result.Handoffs = "Unavailable"
		}
		if *format != "table" {
			return writeOutput(out, *format, result)
		}
		table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
		for _, row := range [][2]string{
			{"ID", record.ID}, {"Name", record.Name}, {"Domain", record.Domain}, {"Status", record.Status},
			{"Parent", record.Parent}, {"Scopes", displayList(record.Scopes)}, {"Description", record.Description},
			{"Priority", record.Priority}, {"Archive reason", record.ArchiveReason},
		} {
			fmt.Fprintf(table, "%s:\t%s\n", row[0], row[1])
		}
		if result.Lineage != nil {
			fmt.Fprintf(table, "Children:\t%s\nAncestry:\t%s\n", displayList(result.Lineage.Children), displayList(result.Lineage.Ancestry))
		}
		if *snapshot {
			fmt.Fprintf(table, "Snapshot:\t%s\n", result.Snapshot)
		}
		if *handoffs {
			fmt.Fprintf(table, "Handoffs:\t%s\n", result.Handoffs)
		}
		return table.Flush()
	})
}

func displayList(values []string) string {
	if len(values) == 0 {
		return "None"
	}
	return strings.Join(values, ", ")
}

func describeLineage(record singularity.Reflection, records []singularity.Reflection) *lineage {
	result := &lineage{Children: []string{}, Ancestry: []string{}}
	parents := make(map[string]string, len(records))
	for _, candidate := range records {
		parents[candidate.Name] = candidate.Parent
		if candidate.Parent == record.Name {
			result.Children = append(result.Children, candidate.Name)
		}
	}
	seen := map[string]bool{record.Name: true}
	for parent := record.Parent; parent != "" && !seen[parent]; parent = parents[parent] {
		result.Ancestry = append(result.Ancestry, parent)
		seen[parent] = true
	}
	return result
}
