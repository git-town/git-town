package flags

import (
	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/spf13/cobra"
)

const allLong = "all"

// All provides type-safe access to the CLI arguments of type configdomain.All.
func All[T ~bool](desc string) (AddFunc, ReadAllFlagFunc[T]) {
	addFlag := func(cmd *cobra.Command) {
		cmd.Flags().BoolP(allLong, "a", false, desc)
	}
	readFlag := func(cmd *cobra.Command) (T, error) {
		value, err := readBoolFlag[configdomain.AllBranches](cmd.Flags(), allLong)
		return T(value), err
	}
	return addFlag, readFlag
}

// ReadAllFlagFunc is the type signature for the function that reads the "all" flag from the args to the given Cobra command.
type ReadAllFlagFunc[T ~bool] func(*cobra.Command) (T, error)
