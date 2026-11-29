package terminal

import (
	"io"
	"strings"
	"unicode"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
)

const Accent = lipgloss.Color("#fbbf24")

type Tone uint8

const (
	Neutral Tone = iota
	Active
	Success
	Warning
	Error
)

type Section struct {
	Title string
	Body  string
	Tone  Tone
}

// Document renders human-readable output with a frame sized to the terminal.
func Document(out io.Writer, title string, sections ...Section) error {
	return Notice(out, title, Active, sections...)
}

func Notice(out io.Writer, title string, tone Tone, sections ...Section) error {
	limit := 88
	if file, ok := out.(interface{ Fd() uintptr }); ok {
		if columns, _, err := term.GetSize(file.Fd()); err == nil && columns > 0 {
			limit = min(limit, columns)
		}
	}
	_, err := io.WriteString(out, RenderDocument(lipgloss.NewRenderer(out), limit, title, tone, sections...))
	return err
}

// RenderDocument fits a document to a known display width and color profile.
func RenderDocument(renderer *lipgloss.Renderer, limit int, title string, tone Tone, sections ...Section) string {
	if limit < 16 {
		return ansi.Wrap(plainDocument(title, sections), max(1, limit), "") + "\n"
	}
	sections = append([]Section(nil), sections...)
	contentWidth := 32
	for i, section := range sections {
		section.Body = plainText(section.Body)
		sections[i] = section
		for _, line := range strings.Split(section.Body, "\n") {
			contentWidth = max(contentWidth, ansi.StringWidth(line))
		}
	}
	width := min(contentWidth, limit-4)
	border := renderer.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#737373", Dark: "#525252"})
	muted := renderer.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#525252", Dark: "#a3a3a3"})
	var doc strings.Builder
	rule := func(left, label, right string, tone Tone) {
		doc.WriteString(border.Render(left))
		remaining := width + 3 - ansi.StringWidth(left)
		if label != "" {
			label = " " + ansi.Truncate(plainText(label), width-2, "…") + " "
			doc.WriteString(toneStyle(renderer, tone).Bold(true).Render(label))
			remaining -= ansi.StringWidth(label)
		}
		doc.WriteString(border.Render(strings.Repeat("─", remaining) + right))
		doc.WriteByte('\n')
	}
	row := func(line string) {
		padding := strings.Repeat(" ", max(0, width-ansi.StringWidth(line)))
		doc.WriteString(border.Render("│") + " " + line + padding + " " + border.Render("│") + "\n")
	}
	rule("┌─", title, "┐", tone)
	for _, section := range sections {
		if section.Title != "" {
			rule("├", section.Title, "┤", section.Tone)
		}
		style := toneStyle(renderer, section.Tone)
		for _, line := range strings.Split(ansi.Wrap(section.Body, width, ""), "\n") {
			row(style.Render(line))
		}
	}
	rule("├", "", "┤", Neutral)
	row(muted.Render("singularity"))
	rule("└", "", "┘", Neutral)
	return doc.String()
}

func toneStyle(renderer *lipgloss.Renderer, tone Tone) lipgloss.Style {
	style := renderer.NewStyle()
	switch tone {
	case Active:
		return style.Foreground(lipgloss.AdaptiveColor{Light: "#92400e", Dark: string(Accent)})
	case Success:
		return style.Foreground(lipgloss.AdaptiveColor{Light: "#166534", Dark: "#4ade80"})
	case Warning:
		return style.Foreground(lipgloss.AdaptiveColor{Light: "#854d0e", Dark: "#fde047"})
	case Error:
		return style.Foreground(lipgloss.AdaptiveColor{Light: "#991b1b", Dark: "#f87171"})
	default:
		return style
	}
}

func StatusTone(status string) Tone {
	switch strings.ToLower(status) {
	case "active":
		return Active
	case "approved", "completed":
		return Success
	case "pending", "blocked":
		return Warning
	case "rejected":
		return Error
	default:
		return Neutral
	}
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
