package config

import (
	"github.com/git-town/git-town/v24/internal/cli/clidomain"
	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/config/envconfig"
)

// DetermineTerminalProgress indicates whether Git Town should report command progress
// through OSC 9;4 terminal sequences.
func DetermineTerminalProgress(env envconfig.EnvVars, interactive clidomain.Interactive, stdoutTTY configdomain.HasTTY) bool {
	return interactive.IsEnabled() && bool(stdoutTTY) && envconfig.SupportsTerminalProgress(env)
}
