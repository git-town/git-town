package print_test

import (
	"strings"
	"testing"

	"github.com/git-town/git-town/v24/internal/cli/clidomain"
	"github.com/git-town/git-town/v24/internal/cli/print"
	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/config/envconfig"
	"github.com/shoenig/test/must"
)

func TestSupportsTerminalProgress(test *testing.T) {
	test.Parallel()
	tests := map[string]bool{
		"":                                                    false,
		"ConEmuANSI=off":                                      false,
		"ConEmuANSI=ON":                                       true,
		"KONSOLE_VERSION=260399":                              false,
		"KONSOLE_VERSION=260400":                              true,
		"PTYXIS_VERSION=47.9":                                 false,
		"PTYXIS_VERSION=48.0":                                 true,
		"TERM=DUMB TERM_PROGRAM=ghostty":                      false,
		"TERM=XTerm-Ghostty":                                  true,
		"TERM=dumb WT_SESSION=1":                              false,
		"TERM=xterm TERM_PROGRAM=Apple_Terminal":              false,
		"TERM=xterm-ghostty":                                  true,
		"TERM_FEATURES=MBT2Sc":                                false,
		"TERM_FEATURES=MBT2ScP":                               true,
		"TERM_PROGRAM=Ghostty":                                true,
		"TERM_PROGRAM=Herdr":                                  true,
		"TERM_PROGRAM=Tmux TERM_PROGRAM_VERSION=3.7":          true,
		"TERM_PROGRAM=WezTerm":                                true,
		"TERM_PROGRAM=ghostty":                                true,
		"TERM_PROGRAM=gnome-terminal":                         true,
		"TERM_PROGRAM=herdr":                                  true,
		"TERM_PROGRAM=tmux TERM_PROGRAM_VERSION=3.10":         true,
		"TERM_PROGRAM=tmux TERM_PROGRAM_VERSION=3.6b":         false,
		"TERM_PROGRAM=tmux TERM_PROGRAM_VERSION=3.7.0":        false,
		"TERM_PROGRAM=tmux TERM_PROGRAM_VERSION=3.7b":         true,
		"TERM_PROGRAM=tmux TERM_PROGRAM_VERSION=4294967296.7": false,
		"TERM_PROGRAM=wezterm":                                true,
		"WT_SESSION=":                                         true,
	}
	for environment, want := range tests {
		test.Run(environment, func(subtest *testing.T) {
			subtest.Parallel()
			envVars := envconfig.NewEnvVars(strings.Fields(environment))
			have := print.SupportsTerminalProgress(envVars, clidomain.InteractiveEnabled, configdomain.HasTTY(true))
			must.EqOp(subtest, want, have)
		})
	}
}
