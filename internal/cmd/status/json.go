package status

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/git-town/git-town/v24/internal/git"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/messages"
	"github.com/git-town/git-town/v24/internal/state/runstate"
	"github.com/git-town/git-town/v24/internal/subshell/subshelldomain"
	. "github.com/git-town/git-town/v24/pkg/prelude"
)

//nolint:tagliatelle // The JSON format uses snake_case.
type JSONData struct {
	Command          Option[string]                    `json:"command"`
	EndBranch        Option[gitdomain.LocalBranchName] `json:"end_branch"`
	RecoveryCommands []string                          `json:"recovery_commands"`
	State            string                            `json:"state"`
}

func NewJSONData(savedState Option[runstate.RunState], filepath runstate.FilePath, gitCommands git.Commands, backend subshelldomain.Querier) (JSONData, error) {
	result := JSONData{
		State:            "none",
		Command:          None[string](),
		EndBranch:        None[gitdomain.LocalBranchName](),
		RecoveryCommands: []string{},
	}
	state, hasState := savedState.Get()
	if !hasState {
		return result, nil
	}
	if state.Command == "" {
		return result, fmt.Errorf(messages.StatusRunstateCommandMissing, filepath)
	}
	result.Command = Some(state.Command)
	if state.IsFinished() {
		result.State = "finished"
		if snapshot, hasSnapshot := state.EndBranchesSnapshot.Get(); hasSnapshot {
			result.EndBranch = snapshot.Active
		}
		result.RecoveryCommands = []string{"undo"}
		return result, nil
	}
	result.State = "unfinished"
	unfinishedDetails, hasUnfinishedDetails := state.UnfinishedDetails.Get()
	if hasUnfinishedDetails {
		result.EndBranch = Some(unfinishedDetails.EndBranch)
	}
	if state.HasAbortProgram() {
		result.RecoveryCommands = append(result.RecoveryCommands, "undo")
	}
	if state.HasRunProgram() {
		result.RecoveryCommands = append(result.RecoveryCommands, "continue")
	}
	if state.CanRecommendSkip(gitCommands, backend) {
		result.RecoveryCommands = append(result.RecoveryCommands, "skip")
	}
	return result, nil
}

func displayJSONStatus(data displayStatusData, gitCommands git.Commands, backend subshelldomain.Querier) error {
	jsonData, err := NewJSONData(data.state, data.filepath, gitCommands, backend)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(jsonData)
}
