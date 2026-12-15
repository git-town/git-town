package forgedomain_test

import (
	"testing"

	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	"github.com/shoenig/test/must"
)

func TestProposalTitle(t *testing.T) {
	t.Parallel()

	t.Run("AddPrefix", func(t *testing.T) {
		t.Parallel()
		have := forgedomain.ProposalTitle("my title").AddPrefix("Draft:")
		must.EqOp(t, forgedomain.ProposalTitle("Draft: my title"), have)
		have = forgedomain.ProposalTitle("Draft: my title").AddPrefix("Draft:")
		must.EqOp(t, forgedomain.ProposalTitle("Draft: my title"), have)
		have = forgedomain.ProposalTitle("draft: my title").AddPrefix("Draft:")
		must.EqOp(t, forgedomain.ProposalTitle("draft: my title"), have)
	})
}
