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
		t.Run("does not have the prefix", func(t *testing.T) {
			t.Parallel()
			give := forgedomain.ProposalTitle("my title")
			have := give.AddPrefix("Draft:")
			want := forgedomain.ProposalTitle("Draft: my title")
			must.EqOp(t, want, have)
		})
		t.Run("has the prefix already", func(t *testing.T) {
			t.Parallel()
			give := forgedomain.ProposalTitle("Draft: my title")
			have := give.AddPrefix("Draft:")
			want := forgedomain.ProposalTitle("Draft: my title")
			must.EqOp(t, want, have)
		})
		t.Run("has the prefix with different case", func(t *testing.T) {
			t.Parallel()
			give := forgedomain.ProposalTitle("draft: my title")
			have := give.AddPrefix("Draft:")
			want := forgedomain.ProposalTitle("draft: my title")
			must.EqOp(t, want, have)
		})
	})
}
