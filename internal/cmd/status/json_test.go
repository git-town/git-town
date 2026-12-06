package status //nolint:testpackage // Keep the JSON projection private to this command.

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/state/runstate"
	"github.com/git-town/git-town/v24/internal/vm/opcodes"
	"github.com/git-town/git-town/v24/internal/vm/program"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/shoenig/test/must"
)

func TestJSONStatus(t *testing.T) {
	t.Parallel()
	finished := runstate.EmptyRunState()
	finished.Command = "sync"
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
			want:  `{"schema_version":1,"state":"finished","command":"sync","end_branch":null,"recovery_commands":["undo"]}`,
		},
		{
			name:  "none",
			state: None[runstate.RunState](),
			want:  `{"schema_version":1,"state":"none","command":null,"end_branch":null,"recovery_commands":[]}`,
		},
		{
			name:  "unfinished with recovery",
			state: Some(unfinished),
			want:  `{"schema_version":1,"state":"unfinished","command":"sync","end_branch":"feature","recovery_commands":["undo","continue","skip"]}`,
		},
		{
			name:  "unfinished without steps",
			state: Some(withoutSteps),
			want:  `{"schema_version":1,"state":"unfinished","command":"sync","end_branch":"feature","recovery_commands":[]}`,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			result, err := newJSONStatus(displayStatusData{
				filepath: runstate.FilePath("runstate.json"),
				state:    testCase.state,
			})
			must.NoError(t, err)
			encoded, err := json.Marshal(result)
			must.NoError(t, err)
			must.EqOp(t, testCase.want, string(encoded))
		})
	}
}

func TestJSONStatusMissingCommand(t *testing.T) {
	t.Parallel()
	_, err := newJSONStatus(displayStatusData{
		filepath: runstate.FilePath("runstate.json"),
		state:    Some(runstate.EmptyRunState()),
	})
	must.ErrorContains(t, err, "persisted runstate in runstate.json has no command")
}
