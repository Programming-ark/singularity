package command

import (
	"encoding/json"
	"fmt"
	sg "github.com/Programming-ark/singularity/singularity"
	"github.com/Programming-ark/singularity/terminal"
	"io"
	"strings"
)

func Daily(action string, args []string, out io.Writer) error {
	options := terminal.Flags(out, "singularity "+action, "")
	var asJSON bool
	if action == "inbox" {
		options.BoolVar(&asJSON, "json", false, "machine-readable context and requests")
	}
	if proceed, err := options.Parse(args); !proceed {
		return err
	}
	if options.NArg() != 0 {
		return fmt.Errorf("usage: singularity %s", action)
	}
	path := sg.PolicyPath
	if action == "inbox" {
		var err error
		path, err = sg.DiscoverPolicy()
		if err != nil {
			return err
		}
	}
	repo, err := sg.OpenReflections(path)
	if err != nil {
		return err
	}
	if action == "history" {
		rows, err := repo.History()
		if err != nil {
			return err
		}
		if rows == "" {
			rows = "No recovery points.\n"
		}
		_, err = fmt.Fprint(out, rows)
		return err
	}
	o, err := repo.Overview()
	if err != nil {
		return err
	}
	if asJSON {
		return json.NewEncoder(out).Encode(o)
	}
	fmt.Fprintln(out, "Context ", o.Name)
	if o.ID != "" {
		fmt.Fprintf(out, "Domain   %s\nParent   %s\n", o.Domain, o.Parent)
	}
	if action != "check" {
		fmt.Fprintf(out, "Review here (%d)\n", len(o.Incoming))
		for _, h := range o.Incoming {
			fmt.Fprintf(out, "  %s  %q -> %s  %q\n", h.ID, h.Source, h.TargetDomain, h.Reason)
		}
		fmt.Fprintf(out, "Requested here (%d)\n", len(o.Outgoing))
		for _, h := range o.Outgoing {
			fmt.Fprintf(out, "  %s  %-9s  %s (review in %s)\n", h.ID, h.Status, h.TargetDomain, h.ResolutionContext)
		}
		if len(o.Incoming)+len(o.Outgoing) > 0 {
			fmt.Fprintln(out, "Inspect with singularity handoff show <id>")
		}
		if action == "inbox" {
			return nil
		}
	}
	changes, err := repo.WorkspaceStatus()
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Uncommitted changes (%d)\n", len(changes))
	issues := 0
	for _, change := range changes {
		label, ok := repo.Ownership(change.Path, o.Domain)
		if !ok {
			issues++
		}
		fmt.Fprintf(out, "  %-10s %q  %s\n", change.Action, change.Path, label)
	}
	if issues > 0 && action == "check" {
		return fmt.Errorf("%d paths need ownership review", issues)
	}
	if o.ID == "" {
		fmt.Fprintf(out, "Start work with singularity start <name> --domain <domain> (domains: %s)\n", strings.Join(repo.Domains(), ", "))
	} else if len(changes) > 0 {
		fmt.Fprintln(out, "Save changes with singularity commit -m <message>")
	} else {
		fmt.Fprintln(out, "Compare committed work with singularity diff")
	}
	return nil
}

func Start(args []string, out io.Writer) error {
	const usage = "singularity start <name> [--domain <domain>] [--description <summary>]"
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
			return terminal.Help(out, "start", usage)
		}
		return fmt.Errorf("usage: %s", usage)
	}
	name := strings.TrimSpace(args[0])
	options := terminal.Flags(out, "singularity start", "<name> [options]")
	domain := options.String("domain", "", "owning domain")
	desc := options.String("description", name, "summary of the work")
	if proceed, err := options.Parse(args[1:]); !proceed {
		return err
	}
	if options.NArg() != 0 {
		return fmt.Errorf("usage: %s", usage)
	}
	repo, err := sg.OpenReflections(sg.PolicyPath)
	if err != nil {
		return err
	}
	if err = repo.Create(sg.Reflection{Name: name, Domain: *domain, Description: *desc}); err != nil {
		return err
	}
	if err = Checkout([]string{name}, out); err != nil {
		return fmt.Errorf("created %q but checkout failed: %w", name, err)
	}
	return nil
}
