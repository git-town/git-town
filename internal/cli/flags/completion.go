package flags

import (
	"fmt"

	"github.com/spf13/cobra"
)

// markFilenameFlag makes shells auto-complete file names for the value of the flag with the given name.
func markFilenameFlag(cmd *cobra.Command, flagName string) {
	if err := cmd.MarkFlagFilename(flagName); err != nil {
		panic(err)
	}
}

// registerValueCompletion makes shells auto-complete the given values for the flag with the given name.
func registerValueCompletion[T fmt.Stringer](cmd *cobra.Command, flagName string, values []T) {
	choices := make([]cobra.Completion, len(values))
	for valueIndex, value := range values {
		choices[valueIndex] = value.String()
	}
	if err := cmd.RegisterFlagCompletionFunc(flagName, cobra.FixedCompletions(choices, cobra.ShellCompDirectiveNoFileComp)); err != nil {
		panic(err)
	}
}
