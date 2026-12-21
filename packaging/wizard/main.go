package main

import (
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
)

func main() {
	a := app.NewWithID("io.singularity.setup")
	a.Settings().SetTheme(setupTheme{theme.DefaultTheme()})
	a.SetIcon(logo)
	w := a.NewWindow("Singularity Setup")
	w.SetPadded(false)
	source, err := payload()
	if err != nil {
		dialog.ShowError(err, w)
	} else {
		setup := newWizard(w, source)
		setup.show()
	}
	w.Resize(windowSize)
	w.CenterOnScreen()
	w.ShowAndRun()
}
