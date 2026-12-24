package envconfig

import (
	"strconv"
	"strings"
)

type terminalDetector struct {
	// the lowercase value of the TERM environment variable
	value string
	// the lowercase value of the TERM_PROGRAM environment variable
	program string
}

func newTerminalDetector(env EnvVars) terminalDetector {
	return terminalDetector{
		value:   strings.ToLower(env.GetOpt(term).GetOr("")),
		program: strings.ToLower(env.GetOpt("TERM_PROGRAM").GetOr("")),
	}
}

func (self terminalDetector) isDumb() bool {
	return self.value == "dumb"
}

func (self terminalDetector) isWezTerm() bool {
	return self.program == "wezterm"
}

func (self terminalDetector) isGhostty() bool {
	return self.program == "ghostty" || self.value == "xterm-ghostty"
}

func (self terminalDetector) isGNOME(env EnvVars) bool {
	ptyxisMajor, _, _ := strings.Cut(env.GetOpt("PTYXIS_VERSION").GetOr(""), ".")
	if version, err := strconv.ParseInt(ptyxisMajor, 10, 32); err == nil && version >= 48 {
		return true
	}
	return self.program == "gnome-terminal"
}

func (self terminalDetector) isKonsole(env EnvVars) bool {
	version, err := strconv.ParseUint(env.GetOpt("KONSOLE_VERSION").GetOr(""), 10, 32)
	if err != nil {
		return false
	}
	return version >= 260400
}

func (self terminalDetector) isHerdr() bool {
	return self.program == "herdr"
}

func (self terminalDetector) isIterm2(env EnvVars) bool {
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

func (self terminalDetector) isTmux(env EnvVars) bool {
	if self.program != "tmux" {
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

func (self terminalDetector) isWindowsTerminal(env EnvVars) bool {
	return env.GetOpt("WT_SESSION").IsSome()
}

func (self terminalDetector) isConEmu(env EnvVars) bool {
	return env.GetOpt("ConEmuANSI").GetOr("") == "ON"
}

// SupportsTerminalProgress indicates whether the terminal described by the given environment
// supports OSC 9;4 progress sequences. Allowlist ported from anstyle-progress 0.1.6.
func SupportsTerminalProgress(env EnvVars) bool {
	detector := newTerminalDetector(env)
	if detector.isDumb() {
		return false
	}
	if detector.isWezTerm() {
		return true
	}
	if detector.isGhostty() {
		return true
	}
	if detector.isGNOME(env) {
		return true
	}
	if detector.isKonsole(env) {
		return true
	}
	if detector.isTmux(env) {
		return true
	}
	if detector.isHerdr() {
		return true
	}
	if detector.isIterm2(env) {
		return true
	}
	if detector.isWindowsTerminal(env) {
		return true
	}
	if detector.isConEmu(env) {
		return true
	}
	return false
}
