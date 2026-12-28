package systemconfig

import (
	"os"

	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/mattn/go-isatty"
)

// DetermineStdoutTTY reports whether standard output is a terminal.
func DetermineStdoutTTY() configdomain.HasTTY {
	fd := os.Stdout.Fd()
	return configdomain.HasTTY(isatty.IsTerminal(fd) || isatty.IsCygwinTerminal(fd))
}

// HasTTY reports whether an interactive terminal is available.
func DetermineTTY() configdomain.HasTTY {
	fd := os.Stdin.Fd()
	if isatty.IsTerminal(fd) || isatty.IsCygwinTerminal(fd) {
		return true
	}
	return canOpenTTY()
}
