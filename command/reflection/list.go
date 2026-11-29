package reflection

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

type summary struct {
	Name   string `json:"name" yaml:"name"`
	Domain string `json:"domain" yaml:"domain"`
	Status string `json:"status" yaml:"status"`
	Parent string `json:"parent" yaml:"parent"`
}

func list(args []string, out io.Writer) error {
	options := flags("list", "[options]", out)
	domain := options.String("domain", "", "filter by ownership domain")
	scope := options.String("scope", "", "filter by scope")
	search := options.String("search", "", "search reflection metadata")
	format := outputFlag(options)
	var status string
	options.Func("status", "active, archived, or blocked", func(value string) error {
		if !slices.Contains([]string{"active", "archived", "blocked"}, value) {
			return fmt.Errorf("invalid status %q", value)
		}
		status = value
		return nil
	})
	return withRepository(options, args, 0, func(repo *singularity.Reflections) error {
		records, err := repo.List()
		if err != nil {
			return err
		}
		result := make([]summary, 0)
		for _, record := range records {
			if (*domain != "" && record.Domain != *domain) ||
				(*scope != "" && !slices.Contains(record.Scopes, *scope)) ||
				(status != "" && !strings.EqualFold(status, record.Status)) ||
				!matchesSearch(record, *search) {
				continue
			}
			result = append(result, summary{record.Name, record.Domain, record.Status, record.Parent})
		}
		if *format != "table" {
			return writeOutput(out, *format, result)
		}
		var rows bytes.Buffer
		table := tabwriter.NewWriter(&rows, 0, 0, 4, ' ', 0)
		fmt.Fprintln(table, "NAME\tDOMAIN\tSTATUS\tPARENT")
		for _, record := range result {
			fmt.Fprintf(table, "%s\t%s\t%s\t%s\n", record.Name, record.Domain, record.Status, record.Parent)
		}
		table.Flush()
		return terminal.Document(out, "reflections", terminal.Section{Body: strings.TrimSuffix(rows.String(), "\n")})
	})
}

func matchesSearch(record singularity.Reflection, query string) bool {
	query = strings.ToLower(query)
	values := append([]string{record.ID, record.Name, record.Domain, record.Status, record.Parent, record.Description, record.Priority, record.ArchiveReason}, record.Scopes...)
	return slices.ContainsFunc(values, func(value string) bool { return strings.Contains(strings.ToLower(value), query) })
}
