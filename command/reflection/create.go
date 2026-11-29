package reflection

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/Programming-ark/singularity/singularity"
	"github.com/Programming-ark/singularity/terminal"
)

func create(args []string, out io.Writer) error {
	options := flags("create", "--name <name> --description <description> [options]", out)
	name := options.String("name", "", "reflection name")
	domain := options.String("domain", "", "owning domain when the active context has no domain")
	description := options.String("description", "", "required summary of the work")
	priority := "normal"
	options.Func("priority", "low, normal, high, or critical", func(value string) error {
		if !slices.Contains([]string{"low", "normal", "high", "critical"}, value) {
			return fmt.Errorf("invalid priority %q", value)
		}
		priority = value
		return nil
	})
	var scopes []string
	options.Func("scope", "area of work (repeatable)", func(value string) error {
		value = strings.TrimSpace(value)
		if value == "" {
			return fmt.Errorf("scope cannot be empty")
		}
		scopes = append(scopes, value)
		return nil
	})
	return withRepository(options, args, 0, func(repo *singularity.Reflections) error {
		if err := repo.Create(singularity.Reflection{
			Name: *name, Domain: *domain, Description: *description, Priority: priority, Scopes: scopes,
		}); err != nil {
			return err
		}
		return terminal.Notice(out, "reflection created", terminal.Success, terminal.Section{Body: "Name  " + strings.TrimSpace(*name)})
	})
}
