package flags

import (
	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/gohacks/stringss"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/spf13/cobra"
)

const compressStrategyLong = "strategy"

// type-safe access to the CLI arguments of type configdomain.CompressStrategy
func CompressStrategy() (AddFunc, ReadCompressStrategyFunc) {
	addFlag := func(cmd *cobra.Command) {
		cmd.Flags().String(compressStrategyLong, "", "override the compress-strategy")
		registerValueCompletion(cmd, compressStrategyLong, configdomain.CompressStrategies())
	}
	readFlag := func(cmd *cobra.Command) (Option[configdomain.CompressStrategy], error) {
		value, err := cmd.Flags().GetString(compressStrategyLong)
		if err != nil {
			return None[configdomain.CompressStrategy](), err
		}
		return configdomain.ParseCompressStrategy(stringss.Trim(value), "--strategy CLI flag")
	}
	return addFlag, readFlag
}

// ReadCompressStrategyFunc is the type signature for the function that reads the compress "strategy" flag from the args to the given Cobra command.
type ReadCompressStrategyFunc func(*cobra.Command) (Option[configdomain.CompressStrategy], error)
