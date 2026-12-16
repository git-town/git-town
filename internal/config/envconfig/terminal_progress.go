package envconfig

import (
	"strconv"
	"strings"
)

// SupportsTerminalProgress indicates whether the terminal described by the given environment
// supports OSC 9;4 progress sequences. Allowlist ported from anstyle-progress 0.1.6.
func SupportsTerminalProgress(env EnvVars) bool {
	termValue := env.GetOpt(term).GetOr("")
	termProgram := env.GetOpt("TERM_PROGRAM").GetOr("")
	switch {
	case strings.EqualFold(termValue, "dumb"):
		return false
	case termFeaturesHasProgress(env.GetOpt("TERM_FEATURES").GetOr("")),
		termProgram == "WezTerm", termProgram == "ghostty", termProgram == "herdr",
		termValue == "xterm-ghostty",
		env.GetOpt("WT_SESSION").IsSome(),
		env.GetOpt("ConEmuANSI").GetOr("") == "ON":
		return true
	}
	ptyxisMajor, _, _ := strings.Cut(env.GetOpt("PTYXIS_VERSION").GetOr(""), ".")
	if version, err := strconv.ParseInt(ptyxisMajor, 10, 32); err == nil && version >= 48 {
		return true
	}
	if version, err := strconv.ParseUint(env.GetOpt("KONSOLE_VERSION").GetOr(""), 10, 32); err == nil && version >= 260400 {
		return true
	}
	return termProgram == "tmux" && tmuxVersionHasProgress(env.GetOpt("TERM_PROGRAM_VERSION").GetOr(""))
}

// iTerm2 advertises OSC 9;4 support with the feature token "P".
func termFeaturesHasProgress(value string) bool {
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

// tmux 3.7 added OSC 9;4 support. Patch releases append a letter, for example "3.7b".
func tmuxVersionHasProgress(version string) bool {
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
