package forgedomain

// ProposalDraft indicates whether to create a proposal as a draft.
type ProposalDraft bool

// Enabled indicates whether draft proposals are enabled.
func (self ProposalDraft) Enabled() bool {
	return bool(self)
}
