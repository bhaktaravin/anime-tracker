//go:build !windows

package ui

// enableVirtualTerminal is a no-op on non-Windows platforms.
// ANSI escape codes are natively supported on Linux and macOS.
func init() {}
