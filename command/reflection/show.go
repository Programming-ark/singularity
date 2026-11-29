package reflection

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/Programming-ark/singularity/singularity"
	"github.com/Programming-ark/singularity/terminal"
)

type lineage struct {
	Children []string `json:"children" yaml:"children"`
	Ancestry []string `json:"ancestry" yaml:"ancestry"`
}

type details struct {
	singularity.Reflection `yaml:",inline"`
	Lineage                *lineage               `json:"lineage,omitempty" yaml:"lineage,omitempty"`
	Snapshot               string                 `json:"snapshot,omitempty" yaml:"snapshot,omitempty"`
	Handoffs               *[]singularity.Handoff `json:"handoffs,omitempty" yaml:"handoffs,omitempty"`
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
			available, err := repo.HasSnapshot(record)
			if err != nil {
				return err
			}
			result.Snapshot = "None"
			if available {
				result.Snapshot = "Available"
			}
		}
		if *handoffs {
			records, err := repo.Handoffs(record.ID)
			if err != nil {
				return err
			}
			result.Handoffs = &records
		}
		if *format != "table" {
			return writeOutput(out, *format, result)
		}
		var metadata bytes.Buffer
		table := tabwriter.NewWriter(&metadata, 0, 0, 2, ' ', 0)
		for _, row := range [][2]string{
			{"ID", record.ID}, {"Name", record.Name}, {"Domain", record.Domain},
			{"Parent context", record.Parent}, {"Priority", record.Priority}, {"Archive reason", record.ArchiveReason},
		} {
			if row[1] != "" {
				fmt.Fprintf(table, "%s\t%s\n", row[0], row[1])
			}
		}
		table.Flush()
		description := record.Description
		if description == "" {
			description = "None recorded"
		}
		sections := []terminal.Section{
			{Body: strings.TrimSuffix(metadata.String(), "\n")},
			{Title: "status", Body: record.Status, Tone: terminal.StatusTone(record.Status)},
			{Title: "description", Body: description},
			{Title: "domain owned paths", Body: displayList(repo.DomainOwnedPaths(record.Domain))},
			{Title: "tags", Body: displayList(record.Scopes)},
		}
		if result.Lineage != nil {
			sections = append(sections, terminal.Section{Title: "lineage", Body: lineageTree(record.Name, result.Lineage)})
		}
		if *snapshot {
			sections = append(sections, terminal.Section{Title: "snapshot", Body: result.Snapshot})
		}
		if result.Handoffs != nil {
			sections = append(sections, terminal.Section{Title: "handoffs", Body: handoffSummary(*result.Handoffs)})
		}
		return terminal.Document(out, "reflection", sections...)
	})
}

func lineageTree(name string, lineage *lineage) string {
	var lines []string
	edge := ""
	depth := 0
	for i := len(lineage.Ancestry) - 1; i >= 0; i-- {
		lines = append(lines, strings.Repeat(" ", max(0, depth-1)*4)+edge+lineage.Ancestry[i])
		depth++
		edge = "└── "
	}
	lines = append(lines, strings.Repeat(" ", max(0, depth-1)*4)+edge+name)
	for i, child := range lineage.Children {
		edge := "├── "
		if i == len(lineage.Children)-1 {
			edge = "└── "
		}
		lines = append(lines, strings.Repeat(" ", depth*4)+edge+child)
	}
	return strings.Join(lines, "\n")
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
