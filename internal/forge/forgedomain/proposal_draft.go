package forgedomain

// ProposalDraft indicates whether to create a proposal as a draft.
type ProposalDraft bool

// ShouldCreateDraftProposals indicates whether to create draft proposals.
func (self ProposalDraft) ShouldCreateDraftProposals() bool {
	return bool(self)
}
