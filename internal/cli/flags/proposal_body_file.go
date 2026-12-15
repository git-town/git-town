package flags

import (
	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/spf13/cobra"
)

const (
	bodyFileLong  = "body-file" // long form of the "body-file" CLI flag
	bodyFileShort = "f"         // short form of the "body-file" CLI flag
)

// provides type-safe access to the CLI arguments of type forgedomain.ProposalBodyFile
func ProposalBodyFile() (AddFunc, ReadProposalBodyFileFlagFunc) {
	addFlag := func(cmd *cobra.Command) {
		cmd.Flags().StringP(bodyFileLong, bodyFileShort, "", "Read the proposal body from the given file (use \"-\" to read from STDIN)")
		markFilenameFlag(cmd, bodyFileLong)
	}
	readFlag := func(cmd *cobra.Command) (Option[forgedomain.ProposalBodyFile], error) {
		return readStringOptFlag[forgedomain.ProposalBodyFile](cmd.Flags(), bodyFileLong)
	}
	return addFlag, readFlag
}

// ReadProposalBodyFileFlagFunc reads forgedomain.ProposalBodyFile from the CLI args.
type ReadProposalBodyFileFlagFunc func(*cobra.Command) (Option[forgedomain.ProposalBodyFile], error)
