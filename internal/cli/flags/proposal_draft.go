package flags

import (
	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	"github.com/spf13/cobra"
)

const draftLong = "draft"

// ProposalDraft provides type-safe access to the CLI arguments of type forgedomain.ProposalDraft.
func ProposalDraft() (AddFunc, ReadProposalDraftFlagFunc) {
	addFlag := func(cmd *cobra.Command) {
		cmd.Flags().Bool(draftLong, false, "create a draft proposal")
	}
	readFlag := func(cmd *cobra.Command) (forgedomain.ProposalDraft, error) {
		return readBoolFlag[forgedomain.ProposalDraft](cmd.Flags(), draftLong)
	}
	return addFlag, readFlag
}

// ReadProposalDraftFlagFunc is the type signature for the function that reads the "draft" flag from the args to the given Cobra command.
type ReadProposalDraftFlagFunc func(*cobra.Command) (forgedomain.ProposalDraft, error)
