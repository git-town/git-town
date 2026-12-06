package status

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/messages"
	. "github.com/git-town/git-town/v24/pkg/prelude"
)

//nolint:tagliatelle // The versioned CLI schema uses snake_case.
type jsonStatus struct {
	SchemaVersion    int                               `json:"schema_version"`
	State            string                            `json:"state"`
	Command          Option[string]                    `json:"command"`
	EndBranch        Option[gitdomain.LocalBranchName] `json:"end_branch"`
	RecoveryCommands []string                          `json:"recovery_commands"`
}

func displayJSONStatus(data displayStatusData) error {
	result, err := newJSONStatus(data)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(result)
}

func newJSONStatus(data displayStatusData) (jsonStatus, error) {
	result := jsonStatus{
		SchemaVersion:    1,
		State:            "none",
		Command:          None[string](),
		EndBranch:        None[gitdomain.LocalBranchName](),
		RecoveryCommands: []string{},
	}
	state, hasState := data.state.Get()
	if !hasState {
		return result, nil
	}
	if state.Command == "" {
		return result, fmt.Errorf(messages.StatusRunstateCommandMissing, data.filepath)
	}
	result.Command = Some(state.Command)
	if state.IsFinished() {
		result.State = "finished"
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
	if hasUnfinishedDetails && unfinishedDetails.CanSkip {
		result.RecoveryCommands = append(result.RecoveryCommands, "skip")
	}
	return result, nil
}
