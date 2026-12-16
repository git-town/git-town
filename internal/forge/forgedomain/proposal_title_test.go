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
		tests := []testCase{
			{old: "my title", prefix: "Draft:", want: "Draft: my title"},
			{old: "Draft: my title", prefix: "Draft:", want: "Draft: my title"},
			{old: "draft: my title", prefix: "Draft:", want: "draft: my title"},
		}
		for _, test := range tests {
			have := test.old.AddPrefix(test.prefix)
			must.EqOp(t, test.want, have)
		}
	})
}

type testCase struct {
	old    forgedomain.ProposalTitle
	prefix string
	want   forgedomain.ProposalTitle
}
