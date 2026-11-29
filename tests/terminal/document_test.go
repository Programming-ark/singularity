package terminal_test

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/Programming-ark/singularity/command"
	"github.com/Programming-ark/singularity/command/handoff"
	"github.com/Programming-ark/singularity/command/reflection"
	"github.com/Programming-ark/singularity/terminal"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

func TestDocumentFitsTerminal(t *testing.T) {
	renderer := lipgloss.NewRenderer(io.Discard)
	renderer.SetColorProfile(termenv.Ascii)
	for _, width := range []int{12, 16, 24, 48, 88} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			body := "  └── 東京\n" + strings.Repeat("x", 150) + "\n\x1b[31mreview"
			got := terminal.RenderDocument(renderer, width, "reflection record", terminal.Active,
				terminal.Section{Title: "description", Body: body})
			if strings.Contains(got, "\x1b") || !strings.Contains(got, "review") {
				t.Fatalf("unexpected redirected text: %q", got)
			}
			lines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
			for _, line := range lines {
				columns := ansi.StringWidth(line)
				if columns > width || (width >= 16 && columns != ansi.StringWidth(lines[0])) {
					t.Fatalf("misaligned output at width %d: %q", width, line)
				}
			}
			if width >= 16 && (!strings.HasPrefix(got, "┌─") || !strings.HasPrefix(lines[len(lines)-1], "└")) {
				t.Fatalf("document is missing its frame: %q", got)
			}
		})
	}
}

func TestDocumentStatusColors(t *testing.T) {
	renderer := lipgloss.NewRenderer(io.Discard)
	renderer.SetColorProfile(termenv.TrueColor)
	renderer.SetHasDarkBackground(true)
	got := terminal.RenderDocument(renderer, 48, "handoff", terminal.Active,
		terminal.Section{Title: "success", Body: "Approved", Tone: terminal.StatusTone("approved")},
		terminal.Section{Title: "warning", Body: "Pending", Tone: terminal.StatusTone("pending")},
		terminal.Section{Title: "error", Body: "Rejected", Tone: terminal.StatusTone("rejected")})
	for _, color := range []string{"251;191;36", "73;222;128", "253;224;71", "248;113;113"} {
		if !strings.Contains(got, "38;2;"+color) {
			t.Fatalf("missing RGB color %s in %q", color, got)
		}
	}
}

func TestRedirectedDocumentUsesPlainText(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	var out bytes.Buffer
	if err := terminal.Notice(&out, "handoff", terminal.Warning, terminal.Section{Body: "Pending"}); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); strings.Contains(got, "\x1b") || !strings.Contains(got, "Pending") {
		t.Fatalf("unexpected redirected output: %q", got)
	}
}

func TestCommandHelpUsesDocumentLayout(t *testing.T) {
	for _, entry := range []struct {
		name string
		run  func([]string, io.Writer) error
		args []string
	}{
		{"init", command.Initialize, []string{"--help"}},
		{"checkout", command.Checkout, []string{"--help"}},
		{"reflection", reflection.Run, []string{"list", "--help"}},
		{"handoff", handoff.Run, []string{"review", "--help"}},
	} {
		t.Run(entry.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := entry.run(entry.args, &out); err != nil {
				t.Fatal(err)
			}
			if got := out.String(); !strings.HasPrefix(got, "┌─") || !strings.Contains(got, "usage") || !strings.Contains(got, "singularity "+entry.name) {
				t.Fatalf("unexpected help output: %q", got)
			}
		})
	}
	var out bytes.Buffer
	if err := handoff.Run([]string{"review", "--unknown"}, &out); err == nil || out.Len() != 0 {
		t.Fatalf("expected one error for the CLI to render, got %v and %q", err, out.String())
	}
}
