package handoff

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/Programming-ark/singularity/singularity"
	"github.com/Programming-ark/singularity/terminal"
)

func list(args []string, out io.Writer) error {
	options := flags("list", "[options]", out)
	source := options.String("source", "", "filter by source domain")
	target := options.String("target", "", "filter by target domain")
	status := options.String("status", "", "filter by status")
	format := outputFlag(options)
	return withRepository(options, args, 0, func(repo *singularity.Reflections) error {
		records, err := repo.ListHandoffs()
		if err != nil {
			return err
		}
		records = slices.DeleteFunc(records, func(record singularity.Handoff) bool {
			return (*source != "" && *source != record.SourceDomain) ||
				(*target != "" && *target != record.TargetDomain) ||
				(*status != "" && !strings.EqualFold(*status, record.Status))
		})
		if *format != "table" {
			return writeOutput(out, *format, records)
		}
		var rows bytes.Buffer
		table := tabwriter.NewWriter(&rows, 0, 0, 3, ' ', 0)
		fmt.Fprintln(table, "ID\tSOURCE\tTARGET\tSTATUS")
		for _, record := range records {
			fmt.Fprintf(table, "%s\t%s\t%s\t%s\n", record.ID, record.Source, record.TargetDomain, record.Status)
		}
		table.Flush()
		return terminal.Document(out, "handoffs", terminal.Section{Body: strings.TrimSuffix(rows.String(), "\n")})
	})
}
