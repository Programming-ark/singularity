package command

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Programming-ark/singularity/singularity"
	"github.com/Programming-ark/singularity/terminal"
	"github.com/mattn/go-isatty"
)

const authorSetup = `singularity config --name "Your Name" --email "you@example.com"`

func Config(args []string, out io.Writer) error {
	flags := terminal.Flags(out, "singularity config", "[user.name|user.email [value]] or singularity config --name NAME --email EMAIL")
	var update singularity.Author
	flags.StringVar(&update.Name, "name", "", "set the workspace Git author name")
	flags.StringVar(&update.Email, "email", "", "set the workspace Git author email")
	if proceed, err := flags.Parse(args); !proceed {
		return err
	}
	if flags.NArg() > 2 || (flags.NFlag() > 0 && flags.NArg() > 0) {
		return fmt.Errorf("usage: %s", flags.UsageLine())
	}
	key := flags.Arg(0)
	if flags.NArg() > 0 {
		switch key {
		case "user.name":
			update.Name = flags.Arg(1)
		case "user.email":
			update.Email = flags.Arg(1)
		default:
			return fmt.Errorf("expected user.name or user.email")
		}
	}
	if flags.NArg() == 2 && flags.Arg(1) == "" {
		return fmt.Errorf("%s cannot be empty", key)
	}
	if flags.NFlag() > 0 && (update.Name == "" || update.Email == "") {
		return fmt.Errorf("provide both fields with %s", authorSetup)
	}
	repo, err := singularity.OpenReflections(singularity.PolicyPath)
	if err != nil {
		return err
	}
	if flags.NArg() == 2 || flags.NFlag() > 0 {
		return repo.SetAuthor(update)
	}
	author, err := repo.Author()
	if err != nil {
		return err
	}
	switch key {
	case "user.name":
		_, err = fmt.Fprintln(out, author.Name)
	case "user.email":
		_, err = fmt.Fprintln(out, author.Email)
	default:
		_, err = fmt.Fprintf(out, "user.name  %s\nuser.email %s\n", author.Name, author.Email)
		if err == nil && (author.Name == "" || author.Email == "") {
			_, err = fmt.Fprintln(out, "Set your workspace author with "+authorSetup)
		}
	}
	return err
}

func interactive(file *os.File) bool {
	return isatty.IsTerminal(file.Fd()) || isatty.IsCygwinTerminal(file.Fd())
}

// A nil input denotes a noninteractive caller. Never consume a pipeline
// or CI input as a person's Git identity.
func ensureAuthor(repo *singularity.Reflections, input io.Reader, out io.Writer) error {
	author, err := repo.Author()
	if err != nil || author.Name != "" && author.Email != "" {
		return err
	}
	if input == nil {
		return errors.New("Git author required for this workspace. Run " + authorSetup)
	}
	fmt.Fprintln(out, "Set your Git author for this workspace. These details appear in commits.")
	scanner := bufio.NewScanner(input)
	var update singularity.Author
	for _, field := range []struct {
		label, current string
		value          *string
	}{
		{"Name", author.Name, &update.Name},
		{"Email", author.Email, &update.Email},
	} {
		if field.current != "" {
			continue
		}
		fmt.Fprintf(out, "%s: ", field.label)
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return err
			}
			return errors.New("author setup cancelled")
		}
		*field.value = strings.TrimSpace(scanner.Text())
		if *field.value == "" {
			return fmt.Errorf("author %s is required", strings.ToLower(field.label))
		}
	}
	return repo.SetAuthor(update)
}
