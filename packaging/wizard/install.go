package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Set by the packager for the exact executable shipped with this wizard.
var version, expectedDigest string

func defaultDir() (string, error) {
	if runtime.GOOS == "windows" {
		if base := os.Getenv("LOCALAPPDATA"); base != "" {
			return filepath.Join(base, "Singularity", "bin"), nil
		}
		return "", errors.New("LOCALAPPDATA is not set. Choose a folder in your user account.")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "bin"), nil
}

func payload() (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(self)
	switch runtime.GOOS {
	case "windows":
		return filepath.Join(dir, "singularity.exe"), nil
	case "darwin":
		dir = filepath.Join(dir, "..", "Resources")
	}
	return filepath.Join(dir, "singularity"), nil
}

type plan struct {
	source, target string
	existing       os.FileInfo
}

func prepare(source, dir string) (plan, error) {
	if !filepath.IsAbs(dir) || strings.ContainsAny(dir, "\r\n\x00") || strings.ContainsRune(dir, os.PathListSeparator) {
		return plan{}, errors.New("Choose an absolute folder path that can be added to PATH.")
	}
	src, err := os.Lstat(source)
	if err != nil || !src.Mode().IsRegular() {
		return plan{}, errors.New("The bundled CLI is missing. Extract the entire archive and open Setup again.")
	}
	if info, err := os.Stat(dir); err == nil && !info.IsDir() {
		return plan{}, errors.New("Choose a folder instead of a file.")
	} else if err != nil && !os.IsNotExist(err) {
		return plan{}, err
	}
	p := plan{source: source, target: filepath.Join(dir, filepath.Base(source))}
	p.existing, err = os.Lstat(p.target)
	if os.IsNotExist(err) {
		return p, nil
	}
	if err != nil {
		return plan{}, err
	}
	if !p.existing.Mode().IsRegular() || os.SameFile(src, p.existing) {
		return plan{}, errors.New("Choose another folder. The destination is a link, a directory or the installer source.")
	}
	return p, nil
}

// Report only whole percentage changes, so a large binary cannot flood the UI.
// The last 15% covers verification, flushing the file, installation and PATH.
type progress func(percent int, stage string)

type copyMeter struct {
	total, written int64
	last           int
	report         progress
}

func (m *copyMeter) Write(data []byte) (int, error) {
	m.written += int64(len(data))
	percent := int(min(m.written, m.total) * 85 / m.total)
	if percent > m.last {
		m.last = percent
		m.report(percent, "Copying Singularity CLI")
	}
	return len(data), nil
}

// Stage in the destination directory. A failed copy or checksum must leave
// the previous executable intact. Only replace a file reviewed by the user.
func (p plan) install(digest string, report progress) error {
	src, err := os.Open(p.source)
	if err != nil {
		return err
	}
	defer src.Close()
	info, err := src.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return errors.New("The CLI is empty or invalid. Extract a fresh copy of the archive.")
	}
	dir := filepath.Dir(p.target)
	if err = os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".singularity-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	sum := sha256.New()
	meter := &copyMeter{total: info.Size(), report: report}
	_, err = io.Copy(io.MultiWriter(tmp, sum, meter), src)
	if err == nil {
		report(86, "Verifying checksum")
		if fmt.Sprintf("%x", sum.Sum(nil)) != digest {
			err = errors.New("The CLI does not match this installer. Download a fresh archive.")
		}
	}
	if err == nil {
		report(90, "Saving executable")
		err = tmp.Chmod(0755)
	}
	if err == nil {
		err = tmp.Sync()
	}
	if err = errors.Join(err, tmp.Close()); err != nil {
		return err
	}

	report(95, "Installing executable")
	if p.existing == nil {
		// Link is exclusive, so a concurrent install cannot be overwritten.
		return os.Link(tmp.Name(), p.target)
	}
	current, err := os.Lstat(p.target)
	if err != nil || !os.SameFile(p.existing, current) || current.ModTime() != p.existing.ModTime() || current.Size() != p.existing.Size() {
		return errors.New("The destination changed during setup. Go back and review it again.")
	}
	return os.Rename(tmp.Name(), p.target)
}

// A PATH failure still leaves a usable CLI. Show manual steps in that case.
func (p plan) run(digest string, updatePath bool, report progress) (installErr, pathErr error) {
	if err := p.install(digest, report); err != nil {
		return err, nil
	}
	if updatePath {
		report(98, "Updating user PATH")
		pathErr = addToPath(filepath.Dir(p.target))
	}
	report(100, "Installation complete")
	return nil, pathErr
}

func pathCommand(dir string) string {
	if runtime.GOOS == "windows" {
		return "$env:Path = '" + strings.ReplaceAll(dir, "'", "''") + ";' + $env:Path"
	}
	return "export PATH='" + strings.ReplaceAll(dir, "'", "'\\''") + "':\"$PATH\""
}
