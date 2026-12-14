package flags

import "github.com/spf13/cobra"

const allLong = "all"

// All provides type-safe access to the "--all" CLI argument.
func All[T ~bool](desc string) (AddFunc, ReadAllFlagFunc[T]) {
	addFlag := func(cmd *cobra.Command) {
		cmd.Flags().BoolP(allLong, "a", false, desc)
	}
	readFlag := func(cmd *cobra.Command) (T, error) {
		return readBoolFlag[T](cmd.Flags(), allLong)
	}
	return addFlag, readFlag
}

// ReadAllFlagFunc is the type signature for the function that reads the "all" flag from the args to the given Cobra command.
type ReadAllFlagFunc[T ~bool] func(*cobra.Command) (T, error)
