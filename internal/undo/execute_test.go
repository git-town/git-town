package undo_test

import (
	"errors"
	"testing"

	"github.com/git-town/git-town/v24/internal/gohacks/stringss"
	"github.com/git-town/git-town/v24/internal/messages"
	"github.com/git-town/git-town/v24/internal/state/runstate"
	"github.com/git-town/git-town/v24/internal/subshell/subshelldomain"
	"github.com/git-town/git-town/v24/internal/undo"
	"github.com/git-town/git-town/v24/internal/vm/opcodes"
	"github.com/git-town/git-town/v24/internal/vm/program"
	"github.com/shoenig/test/must"
)

func TestExecute(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name           string
		status         stringss.ZeroDelineated
		hasOpenChanges bool
	}{
		{name: "broader repository status reports changes", status: "", hasOpenChanges: true},
		{name: "worktree status reports changes", status: "?? file\x00", hasOpenChanges: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			err := undo.Execute(undo.ExecuteArgs{
				Backend:        preAmendmentBackend{status: test.status},
				HasOpenChanges: test.hasOpenChanges,
				RunState: runstate.RunState{RunProgram: program.Program{
					&opcodes.Checkout{Branch: "next"},
					&opcodes.ValidateCleanWorktreeForAmend{BeforeFirstCheckout: false, Branch: "next"},
				}},
			})
			must.EqError(t, err, messages.UndoWalkAmendRequiresCleanWorktree)
		})
	}
}

type preAmendmentBackend struct {
	subshelldomain.RunnerQuerier
	status stringss.ZeroDelineated
}

func (self preAmendmentBackend) QueryTrim(_ string, _ ...string) (stringss.Trimmed, error) {
	return "next", nil
}

func (self preAmendmentBackend) QueryZ(_ string, _ ...string) (stringss.ZeroDelineated, error) {
	return self.status, nil
}

func (self preAmendmentBackend) Run(_ string, _ ...string) error {
	return errors.New("no merge in progress")
}

func TestUndoPreservesChangesAfterCommandFailure(t *testing.T) {
	t.Parallel()
	err := undo.Execute(undo.ExecuteArgs{
		Backend: preAmendmentBackend{status: "?? notes\x00"},
		RunState: runstate.RunState{RunProgram: program.Program{
			&opcodes.CommitAmendIfNeeded{Branch: "next"},
		}},
	})
	must.EqError(t, err, messages.UndoWalkAmendDirty)
}
