package flags

import (
	"cmp"

	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/gohacks/stringss"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/spf13/cobra"
)

const FormatLong = "format"

// type-safe access to the CLI arguments of type configdomain.OutputFormat
func Format() (AddFunc, ReadFormatFlagFunc) {
	addFlag := func(cmd *cobra.Command) {
		cmd.Flags().String(FormatLong, "", "machine-readable output format (json or json-v1)")
		registerValueCompletion(cmd, FormatLong, configdomain.OutputFormatValues)
	}
	readFlag := func(cmd *cobra.Command) (Option[configdomain.OutputFormat], error) {
		text, errFlag := cmd.Flags().GetString(FormatLong)
		format, errParse := configdomain.ParseOutputFormat(stringss.Trim(text), "--format flag")
		return format, cmp.Or(errFlag, errParse)
	}
	return addFlag, readFlag
}

// ReadFormatFlagFunc is the type signature for the function that reads the "format" flag from the args to the given Cobra command.
type ReadFormatFlagFunc func(*cobra.Command) (Option[configdomain.OutputFormat], error)
