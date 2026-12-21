package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func addToPath(dir string) error {
	// Pass the chosen folder as data, never as executable PowerShell.
	const script = `$ErrorActionPreference='Stop'
$path=[Environment]::GetEnvironmentVariable('Path','User')
if (($path -split ';') -notcontains $env:SINGULARITY_BIN) {
  $next=($path,$env:SINGULARITY_BIN | Where-Object { $_ }) -join ';'
  [Environment]::SetEnvironmentVariable('Path',$next,'User')
}`
	ps := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	cmd := exec.Command(ps, "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Env = append(os.Environ(), "SINGULARITY_BIN="+dir)
	return cmd.Run()
}
