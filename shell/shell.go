package shell

import (
	_ "embed"
	"fmt"
	sg "github.com/Programming-ark/singularity/singularity"
	"io"
	"strings"
	"unicode"
)

//go:embed prompt.bash
var bash string

//go:embed prompt.ps1
var powershell string

func Run(args []string, out io.Writer) error {
	switch strings.Join(args, " ") {
	case "bash":
		_, err := fmt.Fprintln(out, bash)
		return err
	case "powershell":
		_, err := fmt.Fprintln(out, powershell)
		return err
	case "prompt":
		path, err := sg.DiscoverPolicy()
		if err != nil {
			return nil
		}
		repo, err := sg.OpenReflections(path)
		if err == nil {
			o, e := repo.Overview()
			if e == nil {
				_, err = fmt.Fprint(out, Prompt(o))
				return err
			}
		}
		_, err = fmt.Fprint(out, "(singularity unavailable)")
		return err
	case "", "--help", "-h":
		_, err := fmt.Fprintln(out, "Git Bash / Bash     source <(singularity shell bash)\nPowerShell          singularity shell powershell | Out-String | Invoke-Expression")
		return err
	default:
		return fmt.Errorf("usage: singularity shell [bash|powershell|prompt]")
	}
}

func Prompt(o sg.Overview) string {
	label := o.Name
	if o.ID != "" {
		label = o.Domain + "/" + label
	}
	label = strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return '?'
		}
		return r
	}, label)
	parts := []string{label}
	if n := len(o.Incoming); n > 0 {
		parts = append(parts, fmt.Sprintf("in:%d", n))
	}
	counts := map[string]int{}
	for _, h := range o.Outgoing {
		counts[h.Status]++
	}
	for i, status := range []string{"Pending", "Rejected", "Approved"} {
		if n := counts[status]; n > 0 {
			parts = append(parts, fmt.Sprintf("%s:%d", []string{"out", "rejected", "approved"}[i], n))
		}
	}
	return "(" + strings.Join(parts, " ") + ")"
}
