package terminal

import (
	"bytes"
	"errors"
	"flag"
	"io"
	"strings"
)

func Help(out io.Writer, command, usage string, sections ...Section) error {
	return Document(out, command, append([]Section{{Title: "usage", Body: usage}}, sections...)...)
}

// Flags leaves parse diagnostics to the CLI error renderer.
type CommandFlags struct {
	*flag.FlagSet
	out   io.Writer
	usage string
}

func Flags(out io.Writer, command, usage string) *CommandFlags {
	options := flag.NewFlagSet(command, flag.ContinueOnError)
	options.SetOutput(io.Discard)
	options.Usage = func() {}
	return &CommandFlags{FlagSet: options, out: out, usage: usage}
}

func (options *CommandFlags) Parse(args []string) (bool, error) {
	err := options.FlagSet.Parse(args)
	if !errors.Is(err, flag.ErrHelp) {
		return err == nil, err
	}
	var defaults bytes.Buffer
	options.SetOutput(&defaults)
	options.PrintDefaults()
	options.SetOutput(io.Discard)
	var sections []Section
	if body := strings.TrimSpace(defaults.String()); body != "" {
		sections = append(sections, Section{Title: "options", Body: body})
	}
	return false, Help(options.out, options.Name(), options.UsageLine(), sections...)
}

func (options *CommandFlags) UsageLine() string {
	return strings.TrimSpace(options.Name() + " " + options.usage)
}
