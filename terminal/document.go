package terminal

import (
	"fmt"
	"io"
	"strings"
	"unicode"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
)

const Accent = lipgloss.Color("#fbbf24")

type Section struct {
	Title string
	Body  string
}

// Document renders human-readable output with a frame sized to the terminal.
func Document(out io.Writer, title string, sections ...Section) error {
	limit := 88
	if file, ok := out.(interface{ Fd() uintptr }); ok {
		if columns, _, err := term.GetSize(file.Fd()); err == nil && columns > 0 {
			limit = min(limit, columns)
		}
	}
	if limit < 16 {
		_, err := fmt.Fprintln(out, plainDocument(title, sections))
		return err
	}

	contentWidth := 32
	for i, section := range sections {
		section.Body = plainText(section.Body)
		sections[i] = section
		for _, line := range strings.Split(section.Body, "\n") {
			contentWidth = max(contentWidth, ansi.StringWidth(line))
		}
	}
	width := min(contentWidth, limit-4)
	renderer := lipgloss.NewRenderer(out)
	border := renderer.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#737373", Dark: "#525252"})
	heading := renderer.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{Light: "#92400e", Dark: string(Accent)})
	muted := renderer.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#525252", Dark: "#a3a3a3"})
	var doc strings.Builder
	rule := func(left, label, right string) {
		doc.WriteString(border.Render(left))
		remaining := width + 3 - ansi.StringWidth(left)
		if label != "" {
			label = " " + ansi.Truncate(plainText(label), width-2, "…") + " "
			doc.WriteString(heading.Render(label))
			remaining -= ansi.StringWidth(label)
		}
		doc.WriteString(border.Render(strings.Repeat("─", remaining) + right))
		doc.WriteByte('\n')
	}
	row := func(line string) {
		padding := strings.Repeat(" ", max(0, width-ansi.StringWidth(line)))
		doc.WriteString(border.Render("│") + " " + line + padding + " " + border.Render("│") + "\n")
	}
	rule("┌─", title, "┐")
	for _, section := range sections {
		if section.Title != "" {
			rule("├", section.Title, "┤")
		}
		for _, line := range strings.Split(ansi.Wrap(section.Body, width, ""), "\n") {
			row(line)
		}
	}
	rule("├", "", "┤")
	row(muted.Render("singularity"))
	rule("└", "", "┘")
	_, err := io.WriteString(out, doc.String())
	return err
}

func plainDocument(title string, sections []Section) string {
	lines := []string{plainText(title)}
	for _, section := range sections {
		if section.Title != "" {
			lines = append(lines, plainText(section.Title))
		}
		lines = append(lines, plainText(section.Body))
	}
	return strings.Join(lines, "\n")
}

func plainText(text string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '\n':
			return r
		case '\t':
			return ' '
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, ansi.Strip(strings.ReplaceAll(text, "\r\n", "\n")))
}
