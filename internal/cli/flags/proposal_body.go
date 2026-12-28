package flags

import (
	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/spf13/cobra"
)

const (
	bodyLong = "body" // long form of the "body" CLI flag
)

// type-safe access to the CLI arguments of type forgedomain.ProposalBody
func ProposalBody(short string) (AddFunc, ReadProposalBodyFlagFunc) {
	addFlag := func(cmd *cobra.Command) {
		cmd.Flags().StringP(bodyLong, short, "", "provide a body for the proposal")
	}
	readFlag := func(cmd *cobra.Command) (Option[forgedomain.ProposalBody], error) {
		if !cmd.Flags().Changed(bodyLong) {
			return None[forgedomain.ProposalBody](), nil
		}
		value, err := cmd.Flags().GetString(bodyLong)
		if err != nil {
			return None[forgedomain.ProposalBody](), err
		}
		return forgedomain.NewProposalBodyOpt(value), nil
	}
	return addFlag, readFlag
}

// ReadCommitMessageFlagFunc defines the type signature for helper functions that provide the value a string CLI flag associated with a Cobra command.
type ReadProposalBodyFlagFunc func(*cobra.Command) (Option[forgedomain.ProposalBody], error)
