package skip_test

import (
	"errors"
	"testing"

	"github.com/git-town/git-town/v24/internal/git"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/gohacks/stringss"
	"github.com/git-town/git-town/v24/internal/messages"
	"github.com/git-town/git-town/v24/internal/skip"
	"github.com/git-town/git-town/v24/internal/state/runstate"
	"github.com/git-town/git-town/v24/internal/subshell/subshelldomain"
	"github.com/git-town/git-town/v24/internal/vm/opcodes"
	"github.com/git-town/git-town/v24/internal/vm/program"
	"github.com/shoenig/test/must"
)

func TestRemoveOpcodesForCurrentBranch(t *testing.T) {
	t.Parallel()

	t.Run("program contains multiple branches", func(t *testing.T) {
		t.Parallel()
		give := program.Program{
			&opcodes.Checkout{Branch: "branch-1"},
			&opcodes.PullCurrentBranch{},
			&opcodes.ProgramEndOfBranch{},
			&opcodes.Checkout{Branch: "branch-2"},
			&opcodes.PullCurrentBranch{},
			&opcodes.ProgramEndOfBranch{},
			&opcodes.Checkout{Branch: "branch-3"},
			&opcodes.PullCurrentBranch{},
			&opcodes.ProgramEndOfBranch{},
		}
		have := skip.RemoveOpcodesForCurrentBranch(give)
		want := program.Program{
			&opcodes.Checkout{Branch: "branch-2"},
			&opcodes.PullCurrentBranch{},
			&opcodes.ProgramEndOfBranch{},
			&opcodes.Checkout{Branch: "branch-3"},
			&opcodes.PullCurrentBranch{},
			&opcodes.ProgramEndOfBranch{},
		}
		must.Eq(t, want.String(), have.String())
	})

	t.Run("program contains no end of branch markers", func(t *testing.T) {
		t.Parallel()
		give := program.Program{
			&opcodes.Checkout{Branch: "branch-1"},
			&opcodes.PullCurrentBranch{},
			&opcodes.Checkout{Branch: "branch-2"},
			&opcodes.PullCurrentBranch{},
			&opcodes.Checkout{Branch: "branch-3"},
			&opcodes.PullCurrentBranch{},
		}
		have := skip.RemoveOpcodesForCurrentBranch(give)
		want := program.Program{}
		must.Eq(t, want.String(), have.String())
	})
}

func TestValidateAmendmentTarget(t *testing.T) {
	t.Parallel()

	const branch gitdomain.LocalBranchName = "feature"
	state := runstate.RunState{RunProgram: program.Program{&opcodes.CommitAmendIfNeeded{Branch: branch}}}

	t.Run("clean worktree", func(t *testing.T) {
		t.Parallel()
		have, err := skip.ValidateAmendmentTarget(state, git.Commands{}, amendmentBackend{status: ""})
		must.NoError(t, err)
		must.True(t, have.EqualSome(branch))
	})

	t.Run("dirty worktree", func(t *testing.T) {
		t.Parallel()
		have, err := skip.ValidateAmendmentTarget(state, git.Commands{}, amendmentBackend{status: "?? file\x00"})
		must.EqError(t, err, messages.SkipWalkAmendRequiresCleanWorktree)
		must.True(t, have.EqualSome(branch))
	})
}

type amendmentBackend struct {
	subshelldomain.RunnerQuerier
	status stringss.ZeroDelineated
}

func (self amendmentBackend) QueryTrim(_ string, _ ...string) (stringss.Trimmed, error) {
	return "feature", nil
}

func (self amendmentBackend) QueryZ(_ string, _ ...string) (stringss.ZeroDelineated, error) {
	return self.status, nil
}

func (self amendmentBackend) Run(_ string, _ ...string) error {
	return errors.New("no merge in progress")
}
