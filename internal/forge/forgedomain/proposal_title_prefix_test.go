package forgedomain_test

import (
	"testing"

	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/shoenig/test/must"
)

func TestPrependProposalTitlePrefix(t *testing.T) {
	t.Parallel()
	have := forgedomain.PrependProposalTitlePrefix(Some(gitdomain.ProposalTitle("my title")), "Draft:", "feature")
	must.EqOp(t, gitdomain.ProposalTitle("Draft: my title"), have)
	have = forgedomain.PrependProposalTitlePrefix(None[gitdomain.ProposalTitle](), "Draft:", "feature")
	must.EqOp(t, gitdomain.ProposalTitle("Draft: feature"), have)
	have = forgedomain.PrependProposalTitlePrefix(Some(gitdomain.ProposalTitle("Draft: my title")), "Draft:", "feature")
	must.EqOp(t, gitdomain.ProposalTitle("Draft: my title"), have)
	have = forgedomain.PrependProposalTitlePrefix(Some(gitdomain.ProposalTitle("draft: my title")), "Draft:", "feature")
	must.EqOp(t, gitdomain.ProposalTitle("draft: my title"), have)
}
