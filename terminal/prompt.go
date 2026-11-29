package terminal

import (
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
)

func PromptTheme() *huh.Theme {
	theme := huh.ThemeCharm()
	accent := lipgloss.AdaptiveColor{Light: "#92400e", Dark: string(Accent)}
	focused := &theme.Focused
	focused.Base = focused.Base.BorderForeground(accent)
	focused.Card = focused.Base
	focused.Title = focused.Title.Foreground(accent)
	focused.TextInput.Prompt = focused.TextInput.Prompt.Foreground(accent)
	focused.SelectSelector = focused.SelectSelector.Foreground(accent)
	focused.MultiSelectSelector = focused.MultiSelectSelector.Foreground(accent)
	focused.SelectedPrefix = focused.SelectedPrefix.Foreground(accent)
	focused.FocusedButton = focused.FocusedButton.Foreground(lipgloss.Color("#171717")).Background(Accent)
	return theme
}
