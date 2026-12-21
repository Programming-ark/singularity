package main

import (
	"fmt"
	"image/color"
	"os/exec"
	"path/filepath"
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

var (
	violet     = rgb(0x6942e8)
	ink        = rgb(0x191928)
	muted      = rgb(0x62667a)
	windowSize = fyne.NewSize(528, 258)
	white      = color.White
	logo       = fyne.NewStaticResource("singularity.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="96" height="96" viewBox="0 0 96 96">
	<rect width="96" height="96" rx="24" fill="#734bff"/>
	<g transform="rotate(-32 48 48)" stroke="white" stroke-width="5" fill="none">
	<circle cx="48" cy="48" r="28" fill="#fff" stroke="none"/>
	<circle cx="48" cy="48" r="22" fill="#734bff" stroke="none"/>
	<ellipse cx="48" cy="48" rx="42" ry="13" fill="#fff" stroke="none"/>
	<ellipse cx="48" cy="48" rx="36" ry="8" fill="#734bff" stroke="none"/>
	<circle cx="48" cy="48" r="14" fill="#fff" stroke="none"/></g></svg>`))
)

func rgb(hex uint32) color.NRGBA {
	return color.NRGBA{uint8(hex >> 16), uint8(hex >> 8), uint8(hex), 255}
}

type setupTheme struct{ fyne.Theme }

func (t setupTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNamePrimary:
		return violet
	case theme.ColorNameBackground:
		return white
	case theme.ColorNameForeground:
		return ink
	case theme.ColorNameInputBackground:
		return white
	case theme.ColorNameButton:
		return rgb(0xf2f3f7)
	case theme.ColorNameInputBorder:
		return rgb(0xcecfdb)
	}
	return t.Theme.Color(name, theme.VariantLight)
}

func (t setupTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText:
		return 12
	case theme.SizeNameCaptionText:
		return 11
	case theme.SizeNameInnerPadding:
		return 7
	case theme.SizeNameInlineIcon:
		return 16
	case theme.SizeNameInputBorder:
		return 1
	case theme.SizeNameInputRadius:
		return 6
	}
	return t.Theme.Size(name)
}

func text(value string, size float32, c color.Color, bold bool) *canvas.Text {
	t := canvas.NewText(value, c)
	t.TextSize = size
	t.TextStyle.Bold = bold
	return t
}

func stack(gap float32, objects ...fyne.CanvasObject) *fyne.Container {
	return container.New(layout.NewCustomPaddedVBoxLayout(gap), objects...)
}

func note(value string) *widget.Label {
	l := widget.NewLabel(value)
	l.Wrapping = fyne.TextWrapWord
	l.Selectable = true
	return l
}

func primary(label string, action func()) fyne.CanvasObject {
	b := widget.NewButton(label, action)
	b.Importance = widget.HighImportance
	return container.NewGridWrap(fyne.NewSize(max(86, b.MinSize().Width+14), 32), b)
}

func secondary(label string, action func()) fyne.CanvasObject {
	b := widget.NewButton(label, action)
	b.Importance = widget.LowImportance
	return b
}

type wizard struct {
	window  fyne.Window
	source  string
	folder  *widget.Entry
	addPath *widget.Check
	plan    plan
}

func newWizard(w fyne.Window, source string) *wizard {
	s := &wizard{window: w, source: source, folder: widget.NewEntry()}
	s.folder.SetPlaceHolder("Choose a folder")
	if dir, err := defaultDir(); err == nil {
		s.folder.SetText(dir)
	}
	s.addPath = widget.NewCheck("Add to my user PATH", nil)
	s.addPath.SetChecked(true)
	return s
}

func (s *wizard) frame(heading string, body, footer fyne.CanvasObject) {
	icon := canvas.NewImageFromResource(logo)
	icon.SetMinSize(fyne.NewSize(28, 28))
	icon.FillMode = canvas.ImageFillContain
	header := container.New(layout.NewCustomPaddedHBoxLayout(10), icon,
		text(heading, 17, ink, true), layout.NewSpacer(), text(version, 11, muted, false))
	content := container.NewBorder(header, footer, nil, nil,
		container.NewVScroll(container.New(layout.NewCustomPaddedLayout(18, 8, 0, 0), body)))
	s.window.SetContent(container.New(layout.NewCustomPaddedLayout(22, 18, 24, 24), content))
}

func status(value string, tint color.Color) fyne.CanvasObject {
	dot := canvas.NewRectangle(tint)
	dot.CornerRadius = 4
	dot.SetMinSize(fyne.NewSize(7, 7))
	return container.New(layout.NewCustomPaddedHBoxLayout(8),
		container.NewCenter(dot), text(value, 12, muted, false))
}

func (s *wizard) show() {
	browse := widget.NewButton("Browse", func() {
		dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil {
				dialog.ShowError(err, s.window)
				return
			}
			if uri != nil {
				s.folder.SetText(filepath.FromSlash(uri.Path()))
			}
		}, s.window)
	})
	folder := container.NewBorder(nil, nil, nil, container.New(layout.NewCustomPaddedLayout(0, 0, 5, 0), browse), s.folder)
	body := stack(7, text("Installation folder", 12, ink, true), folder)
	if runtime.GOOS == "windows" {
		body.Add(s.addPath)
	} else {
		body.Add(text("Setup will show how to add this folder to PATH.", 12, muted, false))
	}

	git, tint := "Git detected", rgb(0x19845b)
	if _, err := exec.LookPath("git"); err != nil {
		git, tint = "Git missing · Required to use the CLI", rgb(0xb56810)
	}
	footer := container.New(layout.NewCustomPaddedHBoxLayout(8),
		status(git, tint), layout.NewSpacer(),
		secondary("Cancel", s.window.Close), primary("Install", s.review))
	s.frame("Install Singularity", body, footer)
}

func (s *wizard) review() {
	p, err := prepare(s.source, s.folder.Text)
	if err != nil {
		dialog.ShowError(err, s.window)
		return
	}
	s.plan = p
	if p.existing == nil {
		s.install()
		return
	}

	path := note(p.target)
	path.Wrapping = fyne.TextWrapBreak
	path.TextStyle.Monospace = true
	body := stack(7, text("Check the destination before replacing this file.", 12, muted, false), path)
	footer := container.NewHBox(layout.NewSpacer(), secondary("Back", s.show),
		primary("Replace and install", s.install))
	s.frame("Replace existing file?", body, footer)
}

// The percentage sits beside the stage label. Keep the track itself slim.
type trackTheme struct{ fyne.Theme }

func (t trackTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText:
		return 1
	case theme.SizeNameInnerPadding, theme.SizeNameInputRadius:
		return 3
	}
	return t.Theme.Size(name)
}

func (s *wizard) progressView() progress {
	stage := text("Preparing installation", 12, ink, false)
	percent := text("0%", 12, violet, true)
	bar := widget.NewProgressBar()
	bar.Max = 100
	bar.TextFormatter = func() string { return "" }
	track := container.NewThemeOverride(bar, trackTheme{fyne.CurrentApp().Settings().Theme()})
	percent.Alignment = fyne.TextAlignTrailing
	line := container.NewBorder(nil, nil, nil, percent, stage)
	body := stack(12, layout.NewSpacer(), line, track, layout.NewSpacer())
	s.frame("Installing Singularity", body, nil)
	return func(value int, message string) {
		stage.Text = message
		stage.Refresh()
		percent.Text = fmt.Sprintf("%d%%", value)
		line.Refresh()
		bar.SetValue(float64(value))
	}
}

func (s *wizard) install() {
	p := s.plan
	updatePath := runtime.GOOS == "windows" && s.addPath.Checked
	s.window.SetCloseIntercept(func() {})
	setProgress := s.progressView()
	go func() {
		err, pathErr := p.run(expectedDigest, updatePath, func(value int, stage string) {
			fyne.Do(func() { setProgress(value, stage) })
		})
		fyne.Do(func() {
			s.window.SetCloseIntercept(nil)
			if err != nil {
				s.show()
				dialog.ShowError(err, s.window)
				return
			}
			s.finish(updatePath, pathErr)
		})
	}()
}

func (s *wizard) finish(updated bool, pathErr error) {
	footer := container.NewHBox(status("100% complete", rgb(0x19845b)), layout.NewSpacer())
	body := stack(9)
	if updated && pathErr == nil {
		body.Add(text("Open a new terminal and run", 12, muted, false))
	} else {
		msg := "Paste the PATH command into Bash or Zsh, then run"
		if runtime.GOOS == "windows" {
			msg = "Paste the PATH command into PowerShell, then run"
			if pathErr != nil {
				body.Add(text("Windows couldn’t update PATH automatically.", 12, rgb(0xa5540e), true))
			}
		}
		body.Add(text(msg, 12, muted, false))
		footer.Add(widget.NewButtonWithIcon("Copy PATH command", theme.ContentCopyIcon(), func() {
			fyne.CurrentApp().Clipboard().SetContent(pathCommand(filepath.Dir(s.plan.target)))
		}))
	}
	command := note("singularity --help")
	command.TextStyle.Monospace = true
	bg := canvas.NewRectangle(rgb(0xf5f5fa))
	bg.CornerRadius = 6
	body.Add(container.NewStack(bg, container.New(layout.NewCustomPaddedLayout(3, 3, 6, 6), command)))
	footer.Add(primary("Finish", s.window.Close))
	s.frame("Singularity installed", body, footer)
}
