package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func ignoreProgress(int, string) {}

func TestInstall(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "singularity")
	dest := filepath.Join(root, "local bin")
	must(t, os.WriteFile(src, []byte("current"), 0644))
	sum := fmt.Sprintf("%x", sha256.Sum256([]byte("current")))
	for _, dir := range []string{"", "relative", root, src} {
		if _, err := prepare(src, dir); err == nil {
			t.Errorf("accepted unsafe location %q", dir)
		}
	}
	p, err := prepare(src, dest)
	must(t, err)
	if p.existing != nil {
		t.Fatal("unexpected replacement")
	}
	must(t, p.install(sum, ignoreProgress))
	if err := p.install(sum, ignoreProgress); err == nil {
		t.Fatal("replaced an unreviewed executable")
	}
	info, err := os.Stat(p.target)
	must(t, err)
	if runtime.GOOS != "windows" && info.Mode().Perm()&0111 == 0 {
		t.Fatal("CLI lacks execute bits")
	}
	upgrade, err := prepare(src, dest)
	must(t, err)
	if upgrade.existing == nil {
		t.Fatal("expected replacement warning")
	}
	must(t, os.WriteFile(src, []byte("update"), 0644))
	if err := upgrade.install(sum, ignoreProgress); err == nil {
		t.Fatal("accepted a damaged package")
	}
	before, err := os.ReadFile(p.target)
	must(t, err)
	if string(before) != "current" {
		t.Fatal("failed update overwrote the current binary")
	}
	must(t, upgrade.install(fmt.Sprintf("%x", sha256.Sum256([]byte("update"))), ignoreProgress))
	after, err := os.ReadFile(p.target)
	must(t, err)
	if string(after) != "update" {
		t.Fatal("update did not take effect")
	}
	files, err := os.ReadDir(dest)
	must(t, err)
	if len(files) != 1 {
		t.Fatal("staging files left behind")
	}
}

func TestChangedDestination(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "singularity")
	dest := filepath.Join(root, "bin")
	must(t, os.Mkdir(dest, 0755))
	must(t, os.WriteFile(src, []byte("new"), 0644))
	target := filepath.Join(dest, "singularity")
	must(t, os.WriteFile(target, []byte("old"), 0644))
	p, err := prepare(src, dest)
	must(t, err)

	// Another process replaces the file after the user reaches Review.
	must(t, os.Rename(target, target+".old"))
	must(t, os.WriteFile(target, []byte("alt"), 0644))
	if err := p.install(fmt.Sprintf("%x", sha256.Sum256([]byte("new"))), ignoreProgress); err == nil {
		t.Fatal("overwrote a replacement that the user did not review")
	}
	data, err := os.ReadFile(target)
	must(t, err)
	if string(data) != "alt" {
		t.Fatal("changed the new destination")
	}
}

func TestPathCommand(t *testing.T) {
	want := `export PATH='/team'\''s tools':"$PATH"`
	if runtime.GOOS == "windows" {
		want = `$env:Path = '/team''s tools;' + $env:Path`
	}
	if got := pathCommand("/team's tools"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestInstallProgress(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "singularity")
	data := bytes.Repeat([]byte("cli"), 400000)
	must(t, os.WriteFile(src, data, 0644))
	p, err := prepare(src, filepath.Join(root, "bin"))
	must(t, err)
	var last, copies int
	report := func(value int, stage string) {
		if value <= last || value > 100 || stage == "" {
			t.Fatalf("invalid progress %d -> %d, %q", last, value, stage)
		}
		if value < 85 {
			copies++
		}
		if value == 100 {
			installed, err := os.ReadFile(p.target)
			must(t, err)
			if !bytes.Equal(installed, data) {
				t.Fatal("reported completion before installation")
			}
		}
		last = value
	}
	if err, _ := p.run("damaged", false, report); err == nil || last >= 90 {
		t.Fatalf("damaged payload reached %d%%, err %v", last, err)
	}
	last, copies = 0, 0
	err, pathErr := p.run(fmt.Sprintf("%x", sha256.Sum256(data)), false, report)
	must(t, err)
	must(t, pathErr)
	if last != 100 || copies < 2 {
		t.Fatalf("expected incremental progress to 100%%, got %d updates, final %d", copies, last)
	}
}

func TestPages(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	a.Settings().SetTheme(setupTheme{theme.DefaultTheme()})
	w := a.NewWindow("Setup")
	w.SetPadded(false)
	w.Resize(windowSize)
	root := t.TempDir()
	source := filepath.Join(root, "singularity")
	must(t, os.WriteFile(source, []byte("new"), 0644))
	s := newWizard(w, source)
	s.folder.SetText("/home/alex/.local/bin")
	if runtime.GOOS == "windows" {
		s.folder.SetText(filepath.Join(filepath.VolumeName(root), string(os.PathSeparator), "Users", "Alex", "AppData", "Local", "Singularity", "bin"))
	}
	version = "v0.1.0-dev"
	defer func() { version = "" }()
	capture := func(step int) {
		w.Resize(windowSize)
		img := w.Canvas().Capture()
		if img.Bounds().Empty() {
			t.Fatal("empty page")
		}
		if dir := os.Getenv("WIZARD_PREVIEWS"); dir != "" {
			f, err := os.Create(filepath.Join(dir, fmt.Sprintf("setup-%d.png", step)))
			must(t, err)
			must(t, png.Encode(f, img))
			must(t, f.Close())
		}
	}
	s.show()
	capture(0)
	bin := filepath.Join(root, "bin")
	must(t, os.Mkdir(bin, 0755))
	must(t, os.WriteFile(filepath.Join(bin, "singularity"), []byte("old"), 0644))
	s.folder.SetText(bin)
	s.review()
	capture(1)
	set := s.progressView()
	set(64, "Copying Singularity CLI")
	capture(2)
	s.finish(true, nil)
	capture(3)
	s.finish(false, errors.New("PATH unavailable"))
	capture(4)
}
