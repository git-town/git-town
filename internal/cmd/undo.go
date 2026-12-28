package cmd

import (
	"cmp"
	"fmt"
	"os"

	"github.com/git-town/git-town/v24/internal/browser/browserdomain"
	"github.com/git-town/git-town/v24/internal/cli/dialog/dialogcomponents"
	"github.com/git-town/git-town/v24/internal/cli/flags"
	"github.com/git-town/git-town/v24/internal/cmd/cmdhelpers"
	"github.com/git-town/git-town/v24/internal/config"
	"github.com/git-town/git-town/v24/internal/config/cliconfig"
	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/execute"
	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/messages"
	"github.com/git-town/git-town/v24/internal/state/runstate"
	"github.com/git-town/git-town/v24/internal/undo"
	"github.com/git-town/git-town/v24/internal/undo/undobranches"
	"github.com/git-town/git-town/v24/internal/validate"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/spf13/cobra"
)

const undoDesc = "Undo the most recent Git Town command"

func determineUndoData(repo execute.OpenRepoResult) (undoData, configdomain.ProgramFlow, error) {
	inputs := dialogcomponents.LoadInputs(os.Environ())
	var emptyResult undoData
	repoStatus, err := repo.Git.RepoStatus(repo.Backend)
	if err != nil {
		return emptyResult, configdomain.ProgramFlowExit, err
	}
	config := repo.UnvalidatedConfig.NormalConfig
	connector, detectedForgeType, err := repo.NewConnector(config.DevURL(repo.Backend))
	if err != nil {
		return emptyResult, configdomain.ProgramFlowExit, err
	}
	branchesSnapshot, stashSize, _, flow, err := execute.LoadRepoSnapshot(execute.LoadRepoSnapshotArgs{
		Backend:               repo.Backend,
		CommandsCounter:       repo.CommandsCounter,
		ConfigSnapshot:        repo.ConfigSnapshot,
		Connector:             connector,
		DetectedForgeType:     detectedForgeType,
		Fetch:                 false,
		FinalMessages:         repo.FinalMessages,
		Frontend:              repo.Frontend,
		Git:                   repo.Git,
		HandleUnfinishedState: false,
		Inputs:                inputs,
		Repo:                  repo,
		RepoStatus:            repoStatus,
		RootDir:               repo.RootDir,
		UnvalidatedConfig:     repo.UnvalidatedConfig,
		ValidateNoOpenChanges: false,
	})
	if err != nil {
		return emptyResult, configdomain.ProgramFlowExit, err
	}
	switch flow {
	case configdomain.ProgramFlowContinue:
	case configdomain.ProgramFlowExit, configdomain.ProgramFlowRestart:
		return emptyResult, flow, nil
	}
	localBranches := branchesSnapshot.Branches.LocalBranches().NamesLocalBranches()
	branchesAndTypes := repo.UnvalidatedConfig.UnvalidatedBranchesAndTypes(branchesSnapshot.Branches.LocalBranches().NamesLocalBranches())
	remotes, err := repo.Git.Remotes(repo.Backend)
	if err != nil {
		return emptyResult, configdomain.ProgramFlowExit, err
	}
	validatedConfig, exit, err := validate.Config(validate.ConfigArgs{
		Backend:            repo.Backend,
		BranchesAndTypes:   branchesAndTypes,
		BranchesToValidate: gitdomain.LocalBranchNames{},
		BranchInfos:        branchesSnapshot.Branches,
		ConfigDir:          repo.ConfigDir,
		ConfigSnapshot:     repo.ConfigSnapshot,
		Connector:          connector,
		Frontend:           repo.Frontend,
		Git:                repo.Git,
		Inputs:             inputs,
		LocalBranches:      localBranches,
		Remotes:            remotes,
		RepoStatus:         repoStatus,
		Unvalidated:        NewMutable(&repo.UnvalidatedConfig),
	})
	if err != nil || exit {
		return emptyResult, configdomain.ProgramFlowExit, err
	}
	previousBranch := repo.Git.PreviouslyCheckedOutBranch(repo.Backend)
	return undoData{
		config:                  validatedConfig,
		connector:               connector,
		detectedForgeType:       detectedForgeType,
		hasOpenChanges:          repoStatus.OpenChanges,
		initialBranchesSnapshot: branchesSnapshot,
		inputs:                  inputs,
		previousBranch:          previousBranch,
		stashSize:               stashSize,
	}, configdomain.ProgramFlowContinue, nil
}

func executeUndo(cliConfig configdomain.PartialConfig, force configdomain.Force) error {
Start:
	repo, err := execute.OpenRepo(execute.OpenRepoArgs{
		CliConfig:        cliConfig,
		IgnoreUnknown:    false,
		PrintBranchNames: true,
		PrintCommands:    true,
		ValidateGitRepo:  true,
		ValidateIsOnline: false,
	})
	if err != nil {
		return err
	}
	data, flow, err := determineUndoData(repo)
	if err != nil {
		return err
	}
	switch flow {
	case configdomain.ProgramFlowContinue:
	case configdomain.ProgramFlowExit:
		return nil
	case configdomain.ProgramFlowRestart:
		goto Start
	}
	runstatePath := runstate.NewRunstatePath(repo.ConfigDir)
	runStateOpt, err := runstate.Load(runstatePath)
	if err != nil {
		return fmt.Errorf(messages.RunstateLoadProblem, err)
	}
	runState, hasRunState := runStateOpt.Get()
	if !hasRunState {
		fmt.Println(messages.UndoNothingToDo)
		return nil
	}
	if !force {
		if endBranchesSnapshot, hasEndBranchesSnapshot := runState.EndBranchesSnapshot.Get(); hasEndBranchesSnapshot {
			branchesWithNewCommits := undobranches.AddedBranchesWithNewCommits(runState.BeginBranchesSnapshot, endBranchesSnapshot, runState.TouchedBranches, data.initialBranchesSnapshot.Branches)
			if len(branchesWithNewCommits) > 0 {
				return fmt.Errorf(messages.UndoBranchHasNewCommits, branchesWithNewCommits.Join(", ")) //lint:ignore ST1005 the trailing punctuation is intentional here
			}
		}
	}
	return undo.Execute(undo.ExecuteArgs{
		Backend:           repo.Backend,
		CommandsCounter:   repo.CommandsCounter,
		Config:            data.config,
		ConfigDir:         repo.ConfigDir,
		Connector:         data.connector,
		DetectedForgeType: data.detectedForgeType,
		FinalMessages:     repo.FinalMessages,
		Force:             force,
		Frontend:          repo.Frontend,
		Git:               repo.Git,
		HasOpenChanges:    data.hasOpenChanges,
		InitialStashSize:  data.stashSize,
		RunState:          runState,
	})
}

type undoData struct {
	config                  config.ValidatedConfig
	connector               Option[forgedomain.Connector]
	detectedForgeType       Option[forgedomain.DetectedForgeType]
	hasOpenChanges          bool
	initialBranchesSnapshot gitdomain.BranchesSnapshot
	inputs                  dialogcomponents.Inputs
	previousBranch          Option[gitdomain.LocalBranchName]
	stashSize               gitdomain.StashSize
}

func undoCmd() *cobra.Command {
	addForceFlag, readForceFlag := flags.Force("undo even if this deletes branches that received new commits or discards uncommitted changes during failed walk --amend recovery")
	addInteractiveFlag, readInteractiveFlag := flags.Interactive()
	addVerboseFlag, readVerboseFlag := flags.Verbose()
	cmd := cobra.Command{
		Args:    cobra.NoArgs,
		GroupID: cmdhelpers.GroupIDErrors,
		Long:    cmdhelpers.Long(undoDesc),
		RunE: func(cmd *cobra.Command, _ []string) error {
			force, errForce := readForceFlag(cmd)
			interactive, errInteractive := readInteractiveFlag(cmd)
			verbose, errVerbose := readVerboseFlag(cmd)
			if err := cmp.Or(errForce, errInteractive, errVerbose); err != nil {
				return err
			}
			cliConfig := cliconfig.New(cliconfig.NewArgs{
				AutoResolve:       None[configdomain.AutoResolve](),
				AutoSync:          None[configdomain.AutoSync](),
				BrowserEnabled:    None[browserdomain.BrowserEnabled](),
				BrowserExecutable: None[browserdomain.BrowserExecutable](),
				Detached:          None[configdomain.Detached](),
				DisplayTypes:      None[configdomain.DisplayTypes](),
				DryRun:            None[configdomain.DryRun](),
				IgnoreUncommitted: None[configdomain.IgnoreUncommitted](),
				Interactive:       interactive,
				Order:             None[configdomain.Order](),
				PushBranches:      None[configdomain.PushBranches](),
				Stash:             None[configdomain.Stash](),
				Verbose:           verbose,
			})
			return executeUndo(cliConfig, force)
		},
		Short: undoDesc,
		Use:   "undo",
	}
	addForceFlag(&cmd)
	addInteractiveFlag(&cmd)
	addVerboseFlag(&cmd)
	return &cmd
}
