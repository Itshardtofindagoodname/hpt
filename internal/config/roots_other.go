//go:build !windows

package config

// extraRoots has no drive letters to discover off Windows; home stays the default.
func extraRoots() []string { return nil }
