//go:build !windows

package main

// Unix users choose which shell profile, if any, to update.
func addToPath(string) error { return nil }
