// Package completions generates shell auto-completion scripts
// for shells that the Cobra framework doesn't support natively.
package completions

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// Nushell provides the source code of a Nushell module
// that provides auto-completion for the given Cobra command tree.
//
// Cobra doesn't support Nushell natively.
// This generator therefore defines an "extern" signature for each command,
// which makes Nushell auto-complete subcommands, flags, and positional arguments.
func Nushell(rootCmd *cobra.Command, includeDescriptions bool) string {
	rootCmd.InitDefaultHelpCmd()
	rootName := rootCmd.Name()
	commands := nushellCommands(rootCmd)
	result := strings.Builder{}
	fmt.Fprintf(&result, "# nushell completion for %s\n", rootName)
	fmt.Fprintf(&result, nushellUsage, rootName)
	completionRequest := cobra.ShellCompRequestCmd
	if !includeDescriptions {
		completionRequest = cobra.ShellCompNoDescRequestCmd
	}
	fmt.Fprintf(&result, nushellHelpers,
		nushellString(nushellBranchesCompleter(rootName)),
		nushellString(nushellRemotesCompleter(rootName)),
		nushellString(nushellCobraCompleter(rootName)),
		rootName,
		completionRequest,
	)
	for _, command := range commands {
		writeNushellArgsCompleter(&result, command, rootName)
		for _, flag := range nushellFlags(command) {
			writeNushellFlagCompleter(&result, command, flag, rootName)
		}
	}
	for _, command := range commands {
		for _, programName := range nushellProgramNames(rootName) {
			writeNushellExtern(&result, command, programName, rootName, includeDescriptions)
		}
	}
	return result.String()
}

// WriteNushell writes a Nushell module providing auto-completion
// for the given Cobra command tree to the given writer.
func WriteNushell(writer io.Writer, rootCmd *cobra.Command, includeDescriptions bool) error {
	_, err := io.WriteString(writer, Nushell(rootCmd, includeDescriptions))
	return err
}

// nushellArgsCompleter provides the name of the Nushell function
// that auto-completes the positional arguments of the given command.
// The second return value indicates whether such a function exists.
func nushellArgsCompleter(command *cobra.Command, rootName string) (string, bool) {
	argsText := nushellArgsText(command)
	if nushellHasCobraArgsCompletion(command) || len(nushellChoices(argsText)) > 0 {
		return nushellCommandArgsCompleter(command, rootName), true
	}
	lowerArgsText := strings.ToLower(argsText)
	if strings.Contains(lowerArgsText, "branch") {
		return nushellBranchesCompleter(rootName), true
	}
	if strings.Contains(lowerArgsText, "remote") {
		return nushellRemotesCompleter(rootName), true
	}
	return "", false
}

// nushellArgsText provides the part of the usage description of the given command
// that describes its positional arguments, for example "[branches]".
func nushellArgsText(command *cobra.Command) string {
	return strings.TrimSpace(strings.TrimPrefix(command.Use, command.Name()))
}

// nushellBranchesCompleter provides the name of the Nushell function that auto-completes branch names.
func nushellBranchesCompleter(rootName string) string {
	return "nu-complete " + rootName + " branches"
}

// nushellChoices provides the fixed values that the given usage description of positional arguments lists,
// for example "yes" and "no" for "[(yes | no)]".
func nushellChoices(argsText string) []string {
	if !strings.Contains(argsText, "|") {
		return []string{}
	}
	cleaned := strings.NewReplacer("[", "", "]", "", "(", "", ")", "", "<", "", ">", "").Replace(argsText)
	result := []string{}
	for choice := range strings.SplitSeq(cleaned, "|") {
		choice = strings.TrimSpace(choice)
		if choice != "" {
			result = append(result, choice)
		}
	}
	return result
}

// nushellCobraCompleter provides the name of the Nushell function
// that asks the executable which values to auto-complete.
// Nushell code calls it via its name without quotes.
func nushellCobraCompleter(rootName string) string {
	return "nu-complete " + rootName + " cobra"
}

// nushellCobraWords provides the Nushell list of words that asks Cobra for completions
// of the given command, followed by the given words.
func nushellCobraWords(command *cobra.Command, rootName string, additionalWords ...string) string {
	words := append(strings.Fields(nushellSubcommandPath(command, rootName)), additionalWords...)
	words = append(words, "")
	quotedWords := make([]string, len(words))
	for wordIndex, word := range words {
		quotedWords[wordIndex] = nushellString(word)
	}
	return "[" + strings.Join(quotedWords, " ") + "]"
}

// nushellCommandArgsCompleter provides the name of the Nushell function
// that auto-completes the positional arguments that are specific to the given command.
func nushellCommandArgsCompleter(command *cobra.Command, rootName string) string {
	return "nu-complete " + rootName + nushellSubcommandPath(command, rootName)
}

// nushellCommands provides the given command and all its visible subcommands, recursively.
func nushellCommands(command *cobra.Command) []*cobra.Command {
	result := []*cobra.Command{command}
	for _, subCommand := range command.Commands() {
		if subCommand.Hidden || subCommand.Deprecated != "" {
			continue
		}
		result = append(result, nushellCommands(subCommand)...)
	}
	return result
}

// nushellFlagCompleter provides the name of the Nushell function
// that auto-completes the value of the given flag of the given command.
func nushellFlagCompleter(command *cobra.Command, flag *pflag.Flag, rootName string) string {
	return nushellCommandArgsCompleter(command, rootName) + " flag-" + flag.Name
}

// nushellFlagType provides the Nushell type of the value of the given flag.
// An empty result means the flag doesn't take a value, i.e. it is a switch.
//
// Flags containing file names use the "glob" type.
// Nushell expands "~" in their unquoted values and auto-completes file names for them.
// The "path" type would also do that, but some Nushell versions convert relative paths into absolute ones,
// which breaks the value "-" (read from STDIN).
func nushellFlagType(flag *pflag.Flag) string {
	if flag.NoOptDefVal != "" {
		return ""
	}
	if _, isFilename := flag.Annotations[cobra.BashCompFilenameExt]; isFilename {
		return "glob"
	}
	switch flag.Value.Type() {
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64":
		return "int"
	}
	return "string"
}

// nushellFlags provides the flags of the given command that the Nushell signature should declare.
//
// Nushell doesn't support flags with optional values, like "--up" and "--up=2".
// Declaring them as switches makes Nushell reject "--up=2".
// Nushell passes undeclared flags through unchanged,
// so leaving them out keeps all their forms working.
func nushellFlags(command *cobra.Command) []*pflag.Flag {
	command.InitDefaultHelpFlag()
	result := []*pflag.Flag{}
	collect := func(flag *pflag.Flag) {
		if nushellHasOptionalValue(flag) {
			return
		}
		result = append(result, flag)
	}
	command.NonInheritedFlags().VisitAll(collect)
	command.InheritedFlags().VisitAll(collect)
	return result
}

// nushellHasCobraArgsCompletion indicates whether Cobra knows how to auto-complete
// the positional arguments of the given command.
func nushellHasCobraArgsCompletion(command *cobra.Command) bool {
	return command.ValidArgsFunction != nil || len(command.ValidArgs) > 0
}

// nushellHasCobraFlagCompletion indicates whether Cobra knows how to auto-complete
// the value of the given flag of the given command.
func nushellHasCobraFlagCompletion(command *cobra.Command, flag *pflag.Flag) bool {
	if nushellFlagType(flag) == "" {
		return false
	}
	_, hasCompletionFunc := command.GetFlagCompletionFunc(flag.Name)
	return hasCompletionFunc
}

// nushellHasOptionalValue indicates whether the given flag takes a value that users can omit,
// like "--up" and "--up=2".
func nushellHasOptionalValue(flag *pflag.Flag) bool {
	return flag.NoOptDefVal != "" && flag.Value.Type() != "bool"
}

// nushellHasSubcommands indicates whether the given command has subcommands that users can call.
func nushellHasSubcommands(command *cobra.Command) bool {
	for _, subCommand := range command.Commands() {
		if !subCommand.Hidden && subCommand.Deprecated == "" {
			return true
		}
	}
	return false
}

// nushellProgramNames provides the names under which users can call the executable with the given name.
// Git Town can be called as "git-town" and as "git town".
func nushellProgramNames(rootName string) []string {
	result := []string{rootName}
	if subcommand, isGitSubcommand := strings.CutPrefix(rootName, "git-"); isGitSubcommand {
		result = append(result, "git "+subcommand)
	}
	return result
}

// nushellRemotesCompleter provides the name of the Nushell function that auto-completes Git remotes.
func nushellRemotesCompleter(rootName string) string {
	return "nu-complete " + rootName + " remotes"
}

// nushellSingleLine provides the given text as a single line that can go into a Nushell comment.
func nushellSingleLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// nushellString provides the given text as a double-quoted Nushell string.
func nushellString(text string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(text) + `"`
}

// nushellSubcommandPath provides the path of the given command without the name of the root command,
// for example " config get-parent".
func nushellSubcommandPath(command *cobra.Command, rootName string) string {
	return strings.TrimPrefix(command.CommandPath(), rootName)
}

// writeNushellArgsCompleter writes the Nushell function that auto-completes
// the positional arguments that are specific to the given command, if the command has such arguments.
// If Cobra knows how to complete them, the function asks the executable.
// Otherwise it provides the fixed values that the usage text of the command lists.
func writeNushellArgsCompleter(builder *strings.Builder, command *cobra.Command, rootName string) {
	completerName := nushellString(nushellCommandArgsCompleter(command, rootName))
	if nushellHasCobraArgsCompletion(command) {
		fmt.Fprintf(builder, "def %s [] {\n  %s %s\n}\n\n", completerName, nushellCobraCompleter(rootName), nushellCobraWords(command, rootName))
		return
	}
	choices := nushellChoices(nushellArgsText(command))
	if len(choices) == 0 {
		return
	}
	quotedChoices := make([]string, len(choices))
	for choiceIndex, choice := range choices {
		quotedChoices[choiceIndex] = nushellString(choice)
	}
	fmt.Fprintf(builder, "def %s [] {\n  [%s]\n}\n\n", completerName, strings.Join(quotedChoices, " "))
}

// writeNushellExtern writes the Nushell signature of the given command when called via the given program name.
func writeNushellExtern(builder *strings.Builder, command *cobra.Command, programName, rootName string, includeDescriptions bool) {
	if includeDescriptions && command.Short != "" {
		fmt.Fprintf(builder, "# %s\n", nushellSingleLine(command.Short))
	}
	fmt.Fprintf(builder, "export extern %s [\n", nushellString(programName+nushellSubcommandPath(command, rootName)))
	if !nushellHasSubcommands(command) {
		// Always accept positional arguments because some commands accept arguments that their usage text doesn't list.
		line := "  ...args: string"
		if completer, hasCompleter := nushellArgsCompleter(command, rootName); hasCompleter {
			line += "@" + nushellString(completer)
		}
		writeNushellLine(builder, line, nushellArgsText(command), includeDescriptions)
	}
	for _, flag := range nushellFlags(command) {
		line := "  --" + flag.Name
		if flag.Shorthand != "" {
			line += "(-" + flag.Shorthand + ")"
		}
		if flagType := nushellFlagType(flag); flagType != "" {
			line += ": " + flagType
		}
		if nushellHasCobraFlagCompletion(command, flag) {
			line += "@" + nushellString(nushellFlagCompleter(command, flag, rootName))
		}
		writeNushellLine(builder, line, flag.Usage, includeDescriptions)
	}
	builder.WriteString("]\n\n")
}

// writeNushellFlagCompleter writes the Nushell function that auto-completes the value of the given flag
// of the given command, if Cobra knows how to complete it.
func writeNushellFlagCompleter(builder *strings.Builder, command *cobra.Command, flag *pflag.Flag, rootName string) {
	if !nushellHasCobraFlagCompletion(command, flag) {
		return
	}
	fmt.Fprintf(builder, "def %s [] {\n  %s %s\n}\n\n",
		nushellString(nushellFlagCompleter(command, flag, rootName)),
		nushellCobraCompleter(rootName),
		nushellCobraWords(command, rootName, "--"+flag.Name),
	)
}

// writeNushellLine writes the given line of a Nushell signature, followed by the given description if wanted.
func writeNushellLine(builder *strings.Builder, line, description string, includeDescriptions bool) {
	builder.WriteString(line)
	if includeDescriptions && description != "" {
		fmt.Fprintf(builder, "  # %s", nushellSingleLine(description))
	}
	builder.WriteString("\n")
}

const nushellUsage = `#
# This file is generated by "%[1]s completions nushell". Don't edit it manually.
# Regenerate it after updating %[1]s.
#
# To install, save this output into a file:
#
#   %[1]s completions nushell | save --force ($nu.default-config-dir | path join "%[1]s-completions.nu")
#
# Then add this line to your config.nu file:
#
#   use ($nu.default-config-dir | path join "%[1]s-completions.nu") *

`

const nushellHelpers = `# provides the names of all local and remote branches
def %s [] {
  let local_branches = (^git for-each-ref --format '%%(refname:short)' refs/heads | complete | get stdout | lines)
  let remote_branches = (^git for-each-ref --format '%%(refname:lstrip=3)' refs/remotes | complete | get stdout | lines | where $it != 'HEAD')
  $local_branches | append $remote_branches | uniq
}

# provides the names of all Git remotes
def %s [] {
  ^git remote | complete | get stdout | lines
}

# asks %[4]s which values to auto-complete after the given words
# and falls back to Nushell's own completions if there are none
def %[3]s [words: list<string>] {
  let completions = (
    ^%[4]s %[5]s ...$words
    | complete
    | get stdout
    | lines
    | where not ($it | str starts-with ':')
    | each {|line|
        let parts = ($line | split row "\t")
        if ($parts | length) > 1 {
          {value: ($parts | first), description: ($parts | last)}
        } else {
          {value: ($parts | first)}
        }
      }
  )
  if ($completions | is-empty) { null } else { $completions }
}

`
