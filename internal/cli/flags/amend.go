package flags

import (
	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/spf13/cobra"
)

const amendLong = "amend"

// Amend provides type-safe access to the CLI argument of type configdomain.Amend.
func Amend() (AddFunc, ReadAmendFlagFunc) {
	addFlag := func(cmd *cobra.Command) {
		cmd.Flags().Bool(amendLong, false, "amend each branch's tip commit with changes made by the command")
	}
	readFlag := func(cmd *cobra.Command) (configdomain.Amend, error) {
		return readBoolFlag[configdomain.Amend](cmd.Flags(), amendLong)
	}
	return addFlag, readFlag
}

type ReadAmendFlagFunc func(*cobra.Command) (configdomain.Amend, error)
