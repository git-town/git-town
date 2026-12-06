package flags

import (
	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/spf13/cobra"
)

// JSON provides type-safe access to the JSON output flag.
func JSON() (AddFunc, ReadJSONFlagFunc) {
	addFlag := func(cmd *cobra.Command) {
		cmd.Flags().Bool("json", false, "display command status as JSON")
	}
	readFlag := func(cmd *cobra.Command) (configdomain.JSON, error) {
		return readBoolFlag[configdomain.JSON](cmd.Flags(), "json")
	}
	return addFlag, readFlag
}

type ReadJSONFlagFunc func(*cobra.Command) (configdomain.JSON, error)
