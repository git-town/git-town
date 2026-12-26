package status_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/git-town/git-town/v24/internal/cmd/status"
	"github.com/git-town/git-town/v24/internal/git"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/gohacks/stringss"
	"github.com/git-town/git-town/v24/internal/state/runstate"
	"github.com/git-town/git-town/v24/internal/subshell/subshelldomain"
	"github.com/git-town/git-town/v24/internal/vm/opcodes"
	"github.com/git-town/git-town/v24/internal/vm/program"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/shoenig/test/must"
)

func TestJSONStatus(t *testing.T) {
	t.Parallel()
	var gitCommands git.Commands
	finished := runstate.EmptyRunState()
	finished.Command = "sync"
	finished.EndBranchesSnapshot = Some(gitdomain.BranchesSnapshot{
		Active: Some(gitdomain.LocalBranchName("main")),
	}) //exhaustruct:ignore
	finishedWithoutBranch := runstate.EmptyRunState()
	finishedWithoutBranch.Command = "sync"
	unfinished := runstate.EmptyRunState()
	unfinished.Command = "sync"
	unfinished.AbortProgram = program.Program{&opcodes.MergeAbort{}}
	unfinished.RunProgram = program.Program{&opcodes.MergeContinue{}}
	unfinished.UnfinishedDetails = MutableSome(&runstate.UnfinishedRunStateDetails{
		CanSkip:   true,
		EndBranch: gitdomain.LocalBranchName("feature"),
		EndTime:   time.Now(),
	})
	withoutSteps := runstate.EmptyRunState()
	withoutSteps.Command = "sync"
	withoutSteps.UnfinishedDetails = MutableSome(&runstate.UnfinishedRunStateDetails{
		CanSkip:   false,
		EndBranch: gitdomain.LocalBranchName("feature"),
		EndTime:   time.Now(),
	})
	for _, testCase := range []struct {
		name  string
		state Option[runstate.RunState]
		want  string
	}{
		{
			name:  "finished",
			state: Some(finished),
			want:  `{"state":"finished","command":"sync","end_branch":"main","recovery_commands":["undo"]}`,
		},
		{
			name:  "finished without a branch snapshot",
			state: Some(finishedWithoutBranch),
			want:  `{"state":"finished","command":"sync","end_branch":null,"recovery_commands":["undo"]}`,
		},
		{
			name:  "none",
			state: None[runstate.RunState](),
			want:  `{"state":"none","command":null,"end_branch":null,"recovery_commands":[]}`,
		},
		{
			name:  "unfinished with recovery",
			state: Some(unfinished),
			want:  `{"state":"unfinished","command":"sync","end_branch":"feature","recovery_commands":["undo","continue","skip"]}`,
		},
		{
			name:  "unfinished without steps",
			state: Some(withoutSteps),
			want:  `{"state":"unfinished","command":"sync","end_branch":"feature","recovery_commands":[]}`,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			result, err := status.NewJSONData(testCase.state, runstate.FilePath("runstate.json"), gitCommands, nil)
			must.NoError(t, err)
			encoded, err := json.Marshal(result)
			must.NoError(t, err)
			must.EqJSON(t, testCase.want, string(encoded))
		})
	}
}

func TestJSONStatusFailedWalkCheckout(t *testing.T) {
	t.Parallel()
	state := runstate.EmptyRunState()
	state.Command = "walk"
	state.RunProgram = program.Program{
		&opcodes.Checkout{Branch: "target"},
		&opcodes.CommitAmendIfNeeded{Branch: "target"},
	}
	state.UnfinishedDetails = MutableSome(&runstate.UnfinishedRunStateDetails{
		CanSkip:   true,
		EndBranch: "previous",
		EndTime:   time.Now(),
	})
	for _, testCase := range []struct {
		current  stringss.Trimmed
		recovery []string
	}{
		{current: "previous", recovery: []string{"continue"}},
		{current: "target", recovery: []string{"continue", "skip"}},
	} {
		t.Run(string(testCase.current), func(t *testing.T) {
			t.Parallel()
			var gitCommands git.Commands
			backend := branchQuerier{current: testCase.current, Querier: nil}
			result, err := status.NewJSONData(Some(state), runstate.FilePath("runstate.json"), gitCommands, backend)
			must.NoError(t, err)
			must.Eq(t, testCase.recovery, result.RecoveryCommands)
		})
	}
}

func TestJSONStatusMissingCommand(t *testing.T) {
	t.Parallel()
	var gitCommands git.Commands
	_, err := status.NewJSONData(Some(runstate.EmptyRunState()), runstate.FilePath("runstate.json"), gitCommands, nil)
	must.ErrorContains(t, err, "persisted runstate in runstate.json has no command")
}

type branchQuerier struct {
	subshelldomain.Querier
	current stringss.Trimmed
}

func (self branchQuerier) QueryTrim(_ string, _ ...string) (stringss.Trimmed, error) {
	return self.current, nil
}
