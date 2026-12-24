package envconfig

import (
	"strconv"
	"strings"
)

// progressDetector is a helper for detecting whether a terminal supports OSC 9;4 progress sequences.
type progressDetector struct {
	// the lowercase term of the TERM environment variable
	term string
	// the lowercase value of the TERM_PROGRAM environment variable
	termProgram string
}

// indicates whether the terminal is https://github.com/Maximus5/ConEmu and supports progress sequences
func (self progressDetector) conEmu(env EnvVars) bool {
	return env.GetOpt("ConEmuANSI").GetOr("") == "ON"
}

func (self progressDetector) ghostty() bool {
	return self.termProgram == "ghostty" || self.term == "xterm-ghostty"
}

func (self progressDetector) gnome(env EnvVars) bool {
	ptyxisMajor, _, _ := strings.Cut(env.GetOpt("PTYXIS_VERSION").GetOr(""), ".")
	if version, err := strconv.ParseInt(ptyxisMajor, 10, 32); err == nil && version >= 48 {
		return true
	}
	return self.termProgram == "gnome-terminal"
}

func (self progressDetector) herdr() bool {
	return self.termProgram == "herdr"
}

// indicates whether TERM=dumb
func (self progressDetector) isDumb() bool {
	return self.term == "dumb"
}

func (self progressDetector) iterm2(env EnvVars) bool {
	// iTerm2 advertises OSC 9;4 support with the feature token "P".
	value := env.GetOpt("TERM_FEATURES").GetOr("")
	current := ""
	for _, char := range value {
		isUpper := char >= 'A' && char <= 'Z'
		if !isUpper && !(char >= 'a' && char <= 'z') && !(char >= '0' && char <= '9') {
			break
		}
		if isUpper {
			if current == "P" {
				return true
			}
			current = ""
		}
		current += string(char)
	}
	return current == "P"
}

func (self progressDetector) konsole(env EnvVars) bool {
	version, err := strconv.ParseUint(env.GetOpt("KONSOLE_VERSION").GetOr(""), 10, 32)
	if err != nil {
		return false
	}
	return version >= 260400
}

func (self progressDetector) tmux(env EnvVars) bool {
	if self.termProgram != "tmux" {
		return false
	}
	version := env.GetOpt("TERM_PROGRAM_VERSION").GetOr("")
	major, minor, ok := strings.Cut(version, ".")
	if ok && minor != "" && minor[len(minor)-1] >= 'a' && minor[len(minor)-1] <= 'z' {
		minor = minor[:len(minor)-1]
	}
	if !ok || strings.TrimLeft(major, "0123456789") != "" || strings.TrimLeft(minor, "0123456789") != "" {
		return false
	}
	majorNum, errMajor := strconv.ParseUint(major, 10, 32)
	minorNum, errMinor := strconv.ParseUint(minor, 10, 32)
	return errMajor == nil && errMinor == nil && (majorNum > 3 || (majorNum == 3 && minorNum >= 7))
}

// indicates whether the terminal is https://github.com/wezterm/wezterm
func (self progressDetector) wezTerm() bool {
	return self.termProgram == "wezterm"
}

func (self progressDetector) windowsTerminal(env EnvVars) bool {
	return env.GetOpt("WT_SESSION").IsSome()
}

// SupportsTerminalProgress indicates whether the terminal described by the given environment
// supports OSC 9;4 progress sequences. Allowlist ported from anstyle-progress 0.1.6.
func SupportsTerminalProgress(env EnvVars) bool {
	detector := newTerminalDetector(env)
	if detector.isDumb() {
		return false
	}
	return false ||
		// keep-sorted start
		detector.conEmu(env) ||
		detector.ghostty() ||
		detector.gnome(env) ||
		detector.herdr() ||
		detector.iterm2(env) ||
		detector.konsole(env) ||
		detector.tmux(env) ||
		detector.wezTerm() ||
		detector.windowsTerminal(env)
	// keep-sorted end
}

func newProgressDetector(env EnvVars) progressDetector {
	return progressDetector{
		term:        strings.ToLower(env.GetOpt(term).GetOr("")),
		termProgram: strings.ToLower(env.GetOpt("TERM_PROGRAM").GetOr("")),
	}
}
