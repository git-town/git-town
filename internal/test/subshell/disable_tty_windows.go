//go:build windows

package subshell

import (
	"os/exec"
)

func disableTTY(_ *exec.Cmd) {
	panic("disabling TTY on Windows not implemented yet")
}
