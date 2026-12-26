package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/git-town/git-town/v24/internal/browser/browserdomain"
	"github.com/git-town/git-town/v24/internal/cli/clidomain"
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
	"github.com/git-town/git-town/v24/internal/skip"
	"github.com/git-town/git-town/v24/internal/state/runstate"
	"github.com/git-town/git-town/v24/internal/validate"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/spf13/cobra"
)

const skipDesc = "Resume the last run Git Town command by skipping the current branch"

func executeSkip(cliConfig configdomain.PartialConfig, park configdomain.Park) error {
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
	data, flow, err := loadSkipData(repo, park)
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
	err = validateSkipData(data, repo)
	if err != nil {
		return err
	}
	return skip.Execute(skip.ExecuteArgs{
		Backend:           repo.Backend,
		CommandsCounter:   repo.CommandsCounter,
		Config:            data.config,
		ConfigDir:         repo.ConfigDir,
		Connector:         data.connector,
		DetectedForgeType: data.detectedForgeType,
		DryRun:            data.config.NormalConfig.DryRun,
		FinalMessages:     repo.FinalMessages,
		Frontend:          repo.Frontend,
		Git:               repo.Git,
		HasOpenChanges:    data.hasOpenChanges,
		InitialBranch:     data.activeBranch,
		Inputs:            data.inputs,
		Park:              park,
		RunState:          data.runState,
	})
}

func loadSkipData(repo execute.OpenRepoResult, park configdomain.Park) (skipData, configdomain.ProgramFlow, error) {
	inputs := dialogcomponents.LoadInputs(os.Environ())
	var emptyResult skipData
	repoStatus, err := repo.Git.RepoStatus(repo.Backend)
	if err != nil {
		return emptyResult, configdomain.ProgramFlowExit, err
	}
	config := repo.UnvalidatedConfig.NormalConfig
	connector, detectedForgeType, err := repo.NewConnector(config.DevURL(repo.Backend))
	if err != nil {
		return emptyResult, configdomain.ProgramFlowExit, err
	}
	branchesSnapshot, _, _, flow, err := execute.LoadRepoSnapshot(execute.LoadRepoSnapshotArgs{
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
	runstatePath := runstate.NewRunstatePath(repo.ConfigDir)
	runStateOpt, err := runstate.Load(runstatePath)
	if err != nil {
		return emptyResult, configdomain.ProgramFlowExit, fmt.Errorf(messages.RunstateLoadProblem, err)
	}
	runState, hasRunState := runStateOpt.Get()
	// Reject unsafe amendment skips before validating the current branch's
	// configuration. A detached snapshot represents HEAD as a synthetic branch.
	if hasRunState && !runState.IsFinished() {
		if _, err := skip.ValidateAmendmentTarget(runState, repo.Git, repo.Backend); err != nil {
			return emptyResult, configdomain.ProgramFlowExit, err
		}
	}
	activeBranch, hasCurrentBranch := branchesSnapshot.Active.Get()
	if !hasCurrentBranch {
		currentBranchOpt, err := repo.Git.CurrentBranch(repo.Backend)
		if err != nil {
			return emptyResult, configdomain.ProgramFlowExit, err
		}
		if currentBranch, has := currentBranchOpt.Get(); has {
			activeBranch = currentBranch
		}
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
		BranchesToValidate: localBranches,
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
	if !hasRunState || runState.IsFinished() {
		return emptyResult, configdomain.ProgramFlowExit, errors.New(messages.SkipNothingToDo)
	}
	return skipData{
		activeBranch:      activeBranch,
		config:            validatedConfig,
		connector:         connector,
		detectedForgeType: detectedForgeType,
		hasOpenChanges:    repoStatus.OpenChanges,
		inputs:            inputs,
		park:              park,
		runState:          runState,
	}, configdomain.ProgramFlowContinue, nil
}

func skipCmd() *cobra.Command {
	addVerboseFlag, readVerboseFlag := flags.Verbose()
	addParkFlag, readParkFlag := flags.Park()
	cmd := cobra.Command{
		Args:    cobra.NoArgs,
		GroupID: cmdhelpers.GroupIDErrors,
		Long:    cmdhelpers.Long(skipDesc),
		RunE: func(cmd *cobra.Command, _ []string) error {
			park, err := readParkFlag(cmd)
			if err != nil {
				return err
			}
			verbose, err := readVerboseFlag(cmd)
			if err != nil {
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
				Interactive:       None[clidomain.Interactive](),
				Order:             None[configdomain.Order](),
				PushBranches:      None[configdomain.PushBranches](),
				Stash:             None[configdomain.Stash](),
				Verbose:           verbose,
			})
			return executeSkip(cliConfig, park)
		},
		Short: skipDesc,
		Use:   "skip",
	}
	addParkFlag(&cmd)
	addVerboseFlag(&cmd)
	return &cmd
}

type skipData struct {
	activeBranch      gitdomain.LocalBranchName
	config            config.ValidatedConfig
	connector         Option[forgedomain.Connector]
	detectedForgeType Option[forgedomain.DetectedForgeType]
	hasOpenChanges    bool
	inputs            dialogcomponents.Inputs
	park              configdomain.Park
	runState          runstate.RunState
}

func validateSkipData(data skipData, repo execute.OpenRepoResult) error {
	if unfinishedDetails, hasUnfinishedDetails := data.runState.UnfinishedDetails.Get(); hasUnfinishedDetails {
		if !unfinishedDetails.CanSkip {
			if data.runState.Command == "walk" {
				return errors.New(messages.SkipWalkBeforeFirstBranch)
			}
			return errors.New(messages.SkipBranchHasConflicts)
		}
	}
	if data.park {
		activeBranchType := data.config.BranchType(data.activeBranch)
		if err := canParkBranchType(activeBranchType, data.activeBranch, repo.FinalMessages); err != nil {
			return err
		}
	}
	return nil
}
