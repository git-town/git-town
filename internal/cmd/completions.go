package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/git-town/git-town/v24/internal/cli/completions"
	"github.com/git-town/git-town/v24/internal/cmd/cmdhelpers"
	"github.com/git-town/git-town/v24/internal/messages"
	"github.com/spf13/cobra"
)

const (
	completionsDesc = "Generate auto-completion for bash, zsh, fish, PowerShell, or Nushell"
	completionsHelp = `
When set up, "git town <TAB>" will auto-complete Git Town subcommands.

To load autocompletion for Bash, run this command:

	source <(git-town completions bash)

To load completions for each session, add the above line to your ~/.bashrc file.


To load autocompletion for Zsh, run this command:

	source <(git-town completions zsh)

To load completions for each session, add the above line to your ~/.zshrc file.


To load autocompletion for Fish, run this command:

	git town completions fish | source

To load completions for each session, add the above line to your ~/.config/fish/config.fish file.


To load autocompletions for Powershell, run this command:

	git town completions powershell | Out-String | Invoke-Expression

To load completions for each session, add the above line to your PowerShell profile.


To load autocompletions for Nushell, save them into a file:

	git town completions nushell | save --force ($nu.default-config-dir | path join "git-town-completions.nu")

Then add this line to your config.nu file:

	use ($nu.default-config-dir | path join "git-town-completions.nu") *

Regenerate the file after updating Git Town.
`
)

// completionTypeNames provides the names of all CompletionType values, separated by "|".
func completionTypeNames() string {
	names := make([]string, len(completionTypes()))
	for typeIndex, completionType := range completionTypes() {
		names[typeIndex] = completionType.String()
	}
	return strings.Join(names, "|")
}

// completionTypes provides all CompletionType values.
func completionTypes() []CompletionType {
	return []CompletionType{
		CompletionTypeBash,
		CompletionTypeZsh,
		CompletionTypeFish,
		CompletionTypePowershell,
		CompletionTypeNushell,
	}
}

// CompletionType defines the valid shells for which Git Town can create auto-completions.
// This is a type-safe enum, see https://npf.io/2022/05/safer-enums.
type CompletionType string

func NewCompletionType(text string) (CompletionType, error) {
	text = strings.ToLower(text)
	for _, completionType := range completionTypes() {
		if text == completionType.String() {
			return completionType, nil
		}
	}
	return CompletionTypeBash, fmt.Errorf(messages.CompletionTypeUnknown, text)
}

func (self CompletionType) String() string { return string(self) }

const (
	CompletionTypeBash       = CompletionType("bash")
	CompletionTypeZsh        = CompletionType("zsh")
	CompletionTypeFish       = CompletionType("fish")
	CompletionTypePowershell = CompletionType("powershell")
	CompletionTypeNushell    = CompletionType("nushell")
)

func completionsCmd(rootCmd *cobra.Command) *cobra.Command {
	completionsNoDescFlag := false
	completionsCmd := cobra.Command{
		Use:                   "completions [" + completionTypeNames() + "]",
		GroupID:               cmdhelpers.GroupIDConfig,
		Args:                  cobra.ExactArgs(1),
		DisableFlagsInUseLine: true,
		Short:                 completionsDesc,
		Long:                  cmdhelpers.Long(completionsDesc, completionsHelp),
		RunE: func(_ *cobra.Command, args []string) error {
			return executeCompletions(args, completionsNoDescFlag, rootCmd)
		},
	}
	completionsCmd.Flags().BoolVar(&completionsNoDescFlag, "no-descriptions", false, "disable completions description for shells that support it")
	return &completionsCmd
}

func executeCompletions(args []string, completionsNoDescFlag bool, rootCmd *cobra.Command) error {
	completionType, err := NewCompletionType(args[0])
	if err != nil {
		return err
	}
	switch completionType {
	case CompletionTypeBash:
		return rootCmd.GenBashCompletion(os.Stdout)
	case CompletionTypeZsh:
		if completionsNoDescFlag {
			return rootCmd.GenZshCompletionNoDesc(os.Stdout)
		}
		return rootCmd.GenZshCompletion(os.Stdout)
	case CompletionTypeFish:
		return rootCmd.GenFishCompletion(os.Stdout, !completionsNoDescFlag)
	case CompletionTypePowershell:
		return rootCmd.GenPowerShellCompletion(os.Stdout)
	case CompletionTypeNushell:
		return completions.WriteNushell(os.Stdout, rootCmd, !completionsNoDescFlag)
	}
	return fmt.Errorf(messages.ArgumentUnknown, args[0])
}
