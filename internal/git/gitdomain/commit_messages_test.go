package gitdomain_test

import (
	"testing"

	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/shoenig/test/must"
)

func TestCommitMessagesJoin(t *testing.T) {
	t.Parallel()
	give := gitdomain.NewCommitMessages("commit 1", "commit 2\n\nbody line 1", "commit 3")
	have := give.Join()
	want := gitdomain.CommitMessage("commit 1\n\ncommit 2\n\nbody line 1\n\ncommit 3")
	must.EqOp(t, want, have)
}

func TestCommitMessagesJoinEmptyList(t *testing.T) {
	t.Parallel()
	give := gitdomain.CommitMessages{}
	have := give.Join()
	want := gitdomain.CommitMessage("")
	must.EqOp(t, want, have)
}
