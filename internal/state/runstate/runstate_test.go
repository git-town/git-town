package runstate_test

import (
	"encoding/json"
	"testing"

	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/state/runstate"
	"github.com/git-town/git-town/v24/internal/vm/opcodes"
	"github.com/git-town/git-town/v24/internal/vm/program"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/shoenig/test/must"
)

func TestRunState(t *testing.T) {
	t.Parallel()

	t.Run("Marshal and Unmarshal", func(t *testing.T) {
		t.Parallel()
		runState := &runstate.RunState{
			BranchInfosLastRun: Some(gitdomain.BranchInfos{
				{
					Local:      Some(gitdomain.BranchData{Name: "branch", SHA: "111111"}),
					RemoteName: Some(gitdomain.RemoteBranchName("origin/branch")),
					RemoteSHA:  Some(gitdomain.SHA("222222")),
					SyncStatus: gitdomain.SyncStatusAhead,
				},
			}),
			Command: "sync",
			DryRun:  true,
			AbortProgram: program.Program{
				&opcodes.BranchCurrentResetToSHAIfNeeded{
					MustHaveSHA: "222222",
					SetToSHA:    "111111",
				},
			},
			RunProgram: program.Program{
				&opcodes.BranchCurrentResetToSHAIfNeeded{
					MustHaveSHA: "222222",
					SetToSHA:    "111111",
				},
			},
			EndBranchesSnapshot: Some(gitdomain.BranchesSnapshot{
				Active: gitdomain.LocalBranchNameOpt("branch-1"),
				Branches: gitdomain.BranchInfos{
					gitdomain.BranchInfo{
						Local:      Some(gitdomain.BranchData{Name: "branch-1", SHA: "111111"}),
						RemoteName: Some(gitdomain.RemoteBranchName("origin/branch-1")),
						RemoteSHA:  Some(gitdomain.SHA("222222")),
						SyncStatus: gitdomain.SyncStatusNotInSync,
					},
					gitdomain.BranchInfo{
						Local:      Some(gitdomain.BranchData{Name: "branch-2", SHA: "333333"}),
						RemoteName: None[gitdomain.RemoteBranchName](),
						RemoteSHA:  None[gitdomain.SHA](),
						SyncStatus: gitdomain.SyncStatusLocalOnly,
					},
				},
				DetachedHead: true,
			}),
			EndConfigSnapshot:     None[configdomain.EndConfigSnapshot](),
			EndStashSize:          Some(gitdomain.StashSize(1)),
			BeginBranchesSnapshot: gitdomain.EmptyBranchesSnapshot(),
			BeginConfigSnapshot: configdomain.BeginConfigSnapshot{
				Global:   configdomain.SingleSnapshot{},
				Local:    configdomain.SingleSnapshot{},
				Unscoped: configdomain.SingleSnapshot{},
			},
			BeginStashSize:           0,
			UndoablePerennialCommits: []gitdomain.SHA{},
			TouchedBranches:          []gitdomain.BranchName{"branch-1", "branch-2"},
		}
		encoded, err := json.MarshalIndent(runState, "", "  ")
		must.NoError(t, err)
		want := `
{
  "AbortProgram": [
    {
      "data": {
        "MustHaveSHA": "222222",
        "SetToSHA": "111111"
      },
      "type": "BranchCurrentResetToSHAIfNeeded"
    }
  ],
  "BeginBranchesSnapshot": {
    "Active": null,
    "Branches": [],
    "DetachedHead": false
  },
  "BeginConfigSnapshot": {
    "Global": {},
    "Local": {},
    "Unscoped": {}
  },
  "BeginStashSize": 0,
  "BranchInfosLastRun": [
    {
      "Local": {
        "Name": "branch",
        "SHA": "111111"
      },
      "RemoteName": "origin/branch",
      "RemoteSHA": "222222",
      "SyncStatus": "ahead"
    }
  ],
  "Command": "sync",
  "DryRun": true,
  "EndBranchesSnapshot": {
    "Active": "branch-1",
    "Branches": [
      {
        "Local": {
          "Name": "branch-1",
          "SHA": "111111"
        },
        "RemoteName": "origin/branch-1",
        "RemoteSHA": "222222",
        "SyncStatus": "not in sync"
      },
      {
        "Local": {
          "Name": "branch-2",
          "SHA": "333333"
        },
        "RemoteName": null,
        "RemoteSHA": null,
        "SyncStatus": "local only"
      }
    ],
    "DetachedHead": true
  },
  "EndConfigSnapshot": null,
  "EndStashSize": 1,
  "FinalUndoProgram": [],
  "RunProgram": [
    {
      "data": {
        "MustHaveSHA": "222222",
        "SetToSHA": "111111"
      },
      "type": "BranchCurrentResetToSHAIfNeeded"
    }
  ],
  "TouchedBranches": [
    "branch-1",
    "branch-2"
  ],
  "UndoablePerennialCommits": [],
  "UndoAPIProgram": [],
  "UnfinishedDetails": null
}`[1:]
		must.EqOp(t, want, string(encoded))
		newRunState := runstate.EmptyRunState()
		err = json.Unmarshal(encoded, &newRunState)
		must.NoError(t, err)
		must.Eq(t, runState, &newRunState)
	})
}

func TestPendingWalkAmendment(t *testing.T) {
	t.Parallel()
	for _, testCase := range []struct {
		name                string
		program             program.Program
		expectedBranch      Option[gitdomain.LocalBranchName]
		commandStarted      bool
		beforeFirstCheckout bool
	}{
		{
			name: "failed command before amendment",
			program: program.Program{
				&opcodes.ExecuteShellCommand{Executable: "format", Args: []string{}},
				&opcodes.CommitAmendIfNeeded{Branch: "current"},
				&opcodes.ProgramEndOfBranch{},
				&opcodes.CommitAmendIfNeeded{Branch: "next"},
			},
			expectedBranch:      Some(gitdomain.LocalBranchName("current")),
			commandStarted:      true,
			beforeFirstCheckout: false,
		},
		{
			name: "failed worktree validation before command",
			program: program.Program{
				&opcodes.ValidateCleanWorktreeForAmend{BeforeFirstCheckout: false, Branch: "current"},
				&opcodes.ExecuteShellCommand{Executable: "format", Args: []string{}},
				&opcodes.CommitAmendIfNeeded{Branch: "current"},
			},
			expectedBranch:      Some(gitdomain.LocalBranchName("current")),
			commandStarted:      false,
			beforeFirstCheckout: false,
		},
		{
			name: "failed validation before first checkout",
			program: program.Program{
				&opcodes.ValidateCleanWorktreeForAmend{BeforeFirstCheckout: true, Branch: "initial"},
				&opcodes.CheckoutIfNeeded{Branch: "next"},
				&opcodes.CommitAmendIfNeeded{Branch: "next"},
			},
			expectedBranch:      None[gitdomain.LocalBranchName](),
			commandStarted:      false,
			beforeFirstCheckout: true,
		},
		{
			name: "ordinary walk",
			program: program.Program{
				&opcodes.ExecuteShellCommand{Executable: "check", Args: []string{}},
				&opcodes.ProgramEndOfBranch{},
			},
			expectedBranch:      None[gitdomain.LocalBranchName](),
			commandStarted:      false,
			beforeFirstCheckout: false,
		},
		{
			name: "amendment exists only in the next branch segment",
			program: program.Program{
				&opcodes.ProgramEndOfBranch{},
				&opcodes.CommitAmendIfNeeded{Branch: "next"},
			},
			expectedBranch:      None[gitdomain.LocalBranchName](),
			commandStarted:      false,
			beforeFirstCheckout: false,
		},
		{
			name:                "no remaining program",
			program:             program.Program{},
			expectedBranch:      None[gitdomain.LocalBranchName](),
			commandStarted:      false,
			beforeFirstCheckout: false,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			state := runstate.EmptyRunState()
			state.Command = "walk"
			state.RunProgram = testCase.program
			encoded, err := json.Marshal(state)
			must.NoError(t, err)
			must.NoError(t, json.Unmarshal(encoded, &state))

			branch, commandStarted := state.PendingWalkAmendment()
			must.Eq(t, testCase.expectedBranch, branch)
			must.Eq(t, testCase.commandStarted, commandStarted)
			must.Eq(t, testCase.beforeFirstCheckout, state.IsBeforeFirstWalkAmendmentCheckout())
			must.Eq(t, testCase.program, state.RunProgram)
		})
	}
}
