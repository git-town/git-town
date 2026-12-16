package cmd

import (
	"cmp"
	"errors"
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
	"github.com/git-town/git-town/v24/internal/validate"
	"github.com/git-town/git-town/v24/internal/vm/interpreter/fullinterpreter"
	"github.com/git-town/git-town/v24/internal/vm/opcodes"
	"github.com/git-town/git-town/v24/internal/vm/optimizer"
	"github.com/git-town/git-town/v24/internal/vm/program"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/spf13/cobra"
)

const (
	walkCmd  = "walk"
	walkDesc = "Run a command on each local feature branch"
	walkHelp = `
Executes the given command on each local feature branch in stack order.
Stops if the command exits with an error,
giving you a chance to investigate and fix the issue.

* use "git town continue" to retry the failed step on the current branch
* use "git town skip" to move on to the next branch
* use "git town undo" to abort the iteration and undo all changes made
* use "git town status reset" to abort the iteration and keep all changes made

If no shell command is provided, drops you into an interactive shell for each branch.
You can manually run any shell commands,
then proceed to the next branch with "git town continue".

With --amend, Git Town stages changes left by a successful command
and amends the tip commit on each affected branch.
This rewrites local history while preserving the commit messages.
The command skips observed and contribution branches.
In a stack, each tip is amended independently. A child branch keeps
its original parent commit, so repair the ancestry separately if needed.
If an amendment fails, fix the problem and run "git town continue"
to retry it. The --amend option requires a command that leaves the branch
checked out. Git Town stops before running the command if uncommitted
changes remain in the worktree after stashing or checking out a branch.

For example, "git town walk --stack --amend -- gofmt -w ." applies and
amends formatting changes on each branch in the stack.

Consider this stack:

main
	\
   branch-1
	 	\
     branch-2
		 	\
       branch-3

Running "git town walk --stack make lint" produces this output:

[branch-1] make lint
... output of make lint

[branch-2] make lint
... output of make lint

[branch-3] make lint
... output of make lint
`
)

func determineWalkData(repo execute.OpenRepoResult, all configdomain.AllBranches, amend configdomain.Amend, stack configdomain.FullStack) (walkData, configdomain.ProgramFlow, error) {
	inputs := dialogcomponents.LoadInputs(os.Environ())
	var emptyResult walkData
	repoStatusReader := repo.Git.RepoStatus
	if amend {
		if !bool(repo.UnvalidatedConfig.NormalConfig.DryRun) && repo.Git.HasMergeInProgress(repo.Backend) {
			return emptyResult, configdomain.ProgramFlowExit, errors.New(messages.WalkAmendMergeInProgress)
		}
		repoStatusReader = repo.Git.RepoStatusWithAllUntrackedFiles
	}
	repoStatus, err := repoStatusReader(repo.Backend)
	if err != nil {
		return emptyResult, configdomain.ProgramFlowExit, err
	}
	config := repo.UnvalidatedConfig.NormalConfig
	connector, detectedForgeType, err := repo.NewConnector(config.DevURL(repo.Backend))
	if err != nil {
		return emptyResult, configdomain.ProgramFlowExit, err
	}
	branchesSnapshot, stashSize, branchInfosLastRun, flow, err := execute.LoadRepoSnapshot(execute.LoadRepoSnapshotArgs{
		Backend:               repo.Backend,
		CommandsCounter:       repo.CommandsCounter,
		ConfigSnapshot:        repo.ConfigSnapshot,
		Connector:             connector,
		DetectedForgeType:     detectedForgeType,
		Fetch:                 false,
		FinalMessages:         repo.FinalMessages,
		Frontend:              repo.Frontend,
		Git:                   repo.Git,
		HandleUnfinishedState: true,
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
	if branchesSnapshot.DetachedHead {
		return emptyResult, configdomain.ProgramFlowExit, errors.New(messages.WalkDetachedHead)
	}
	previousBranch := repo.Git.PreviouslyCheckedOutBranch(repo.Backend)
	initialBranch, hasInitialBranch := branchesSnapshot.Active.Get()
	if !hasInitialBranch {
		return emptyResult, configdomain.ProgramFlowExit, errors.New(messages.CurrentBranchCannotDetermine)
	}
	localBranches := branchesSnapshot.Branches.LocalBranches().NamesLocalBranches()
	branchesAndTypes := repo.UnvalidatedConfig.UnvalidatedBranchesAndTypes(localBranches)
	remotes, err := repo.Git.Remotes(repo.Backend)
	if err != nil {
		return emptyResult, configdomain.ProgramFlowExit, err
	}
	validatedConfig, exit, err := validate.Config(validate.ConfigArgs{
		Backend:            repo.Backend,
		BranchesAndTypes:   branchesAndTypes,
		BranchesToValidate: gitdomain.LocalBranchNames{initialBranch},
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
	validatedBranchesAndTypes := validatedConfig.BranchesAndTypes(localBranches)
	mainAndPerennialBranches := validatedBranchesAndTypes.BranchesOfTypes(configdomain.BranchTypePerennialBranch, configdomain.BranchTypeMainBranch)
	branchesToWalk := gitdomain.LocalBranchNames{}
	switch {
	case all.Enabled():
		branchesToWalk = localBranches.Remove(mainAndPerennialBranches...)
	case stack.Enabled():
		branchesToWalk = validatedConfig.NormalConfig.Lineage.BranchLineageWithoutRoot(initialBranch, mainAndPerennialBranches, validatedConfig.NormalConfig.Order).Remove(mainAndPerennialBranches...)
	}
	branchesInOtherWorktrees := branchesSnapshot.Branches.BranchesInOtherWorktrees()
	branchesInCurrentWorktree := branchesToWalk.Remove(branchesInOtherWorktrees...)
	if amend {
		branchesInCurrentWorktree = amendableWalkBranches(branchesInCurrentWorktree, &validatedConfig)
	}
	return walkData{
		branchesSnapshot:   branchesSnapshot,
		branchesToWalk:     branchesInCurrentWorktree,
		branchInfosLastRun: branchInfosLastRun,
		config:             validatedConfig,
		connector:          connector,
		detectedForgeType:  detectedForgeType,
		hasOpenChanges:     repoStatus.OpenChanges,
		initialBranch:      initialBranch,
		inputs:             inputs,
		previousBranch:     previousBranch,
		stashSize:          stashSize,
	}, configdomain.ProgramFlowContinue, nil
}

func amendableWalkBranches(candidates gitdomain.LocalBranchNames, validatedConfig *config.ValidatedConfig) gitdomain.LocalBranchNames {
	result := make(gitdomain.LocalBranchNames, 0, len(candidates))
	for _, branch := range candidates {
		branchType := validatedConfig.BranchType(branch)
		if branchType == configdomain.BranchTypeContributionBranch || branchType == configdomain.BranchTypeObservedBranch {
			continue
		}
		result = append(result, branch)
	}
	return result
}

type executeWalkArgs struct {
	allBranches configdomain.AllBranches
	amend       configdomain.Amend
	argv        []string
	cliConfig   configdomain.PartialConfig
	stack       configdomain.FullStack
}

func executeWalk(args executeWalkArgs) error {
	if args.amend && len(args.argv) == 0 {
		return errors.New(messages.WalkAmendRequiresCommand)
	}
Start:
	repo, err := execute.OpenRepo(execute.OpenRepoArgs{
		CliConfig:        args.cliConfig,
		IgnoreUnknown:    false,
		PrintBranchNames: true,
		PrintCommands:    true,
		ValidateGitRepo:  true,
		ValidateIsOnline: false,
	})
	if err != nil {
		return err
	}
	if len(args.argv) == 0 && repo.UnvalidatedConfig.NormalConfig.DryRun {
		return errors.New(messages.WalkNoDryRun)
	}
	if err := validateArgs(args.allBranches, args.stack); err != nil {
		return err
	}
	data, flow, err := determineWalkData(repo, args.allBranches, args.amend, args.stack)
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
	runProgram := walkProgram(args.argv, args.amend, data)
	runState := runstate.RunState{
		BeginBranchesSnapshot: data.branchesSnapshot,
		BeginConfigSnapshot:   repo.ConfigSnapshot,
		BeginStashSize:        data.stashSize,
		BranchInfosLastRun:    data.branchInfosLastRun,
		Command:               walkCmd,
		DryRun:                data.config.NormalConfig.DryRun,
		EndBranchesSnapshot:   None[gitdomain.BranchesSnapshot](),
		EndConfigSnapshot:     None[configdomain.EndConfigSnapshot](),
		EndStashSize:          None[gitdomain.StashSize](),
		RunProgram:            runProgram,
		TouchedBranches:       runProgram.TouchedBranches(),
		UndoAPIProgram:        program.Program{},
	}
	return fullinterpreter.Execute(fullinterpreter.ExecuteArgs{
		Backend:                 repo.Backend,
		CommandsCounter:         repo.CommandsCounter,
		Config:                  data.config,
		ConfigDir:               repo.ConfigDir,
		Connector:               data.connector,
		DetectedForgeType:       data.detectedForgeType,
		DryRun:                  data.config.NormalConfig.DryRun,
		FinalMessages:           repo.FinalMessages,
		Frontend:                repo.Frontend,
		Git:                     repo.Git,
		HasOpenChanges:          data.hasOpenChanges,
		InitialBranch:           data.initialBranch,
		InitialBranchesSnapshot: data.branchesSnapshot,
		InitialConfigSnapshot:   repo.ConfigSnapshot,
		InitialStashSize:        data.stashSize,
		Inputs:                  data.inputs,
		PendingCommand:          None[string](),
		RunState:                runState,
	})
}

type walkData struct {
	branchesSnapshot   gitdomain.BranchesSnapshot
	branchesToWalk     gitdomain.LocalBranchNames
	branchInfosLastRun Option[gitdomain.BranchInfos]
	config             config.ValidatedConfig
	connector          Option[forgedomain.Connector]
	detectedForgeType  Option[forgedomain.DetectedForgeType]
	hasOpenChanges     bool
	initialBranch      gitdomain.LocalBranchName
	inputs             dialogcomponents.Inputs
	previousBranch     Option[gitdomain.LocalBranchName]
	stashSize          gitdomain.StashSize
}

func parseArgs(args []string) (bool, string, []string) {
	if len(args) == 0 {
		return false, "", []string{}
	}
	return true, args[0], args[1:]
}

func validateArgs(all configdomain.AllBranches, stack configdomain.FullStack) error {
	if all.Enabled() == stack.Enabled() {
		return errors.New(messages.WalkAllOrStack)
	}
	return nil
}

func walkCommand() *cobra.Command {
	addAllFlag, readAllFlag := flags.All[configdomain.AllBranches]("iterate all local branches")
	addAmendFlag, readAmendFlag := flags.Amend()
	addDryRunFlag, readDryRunFlag := flags.DryRun()
	addInteractiveFlag, readInteractiveFlag := flags.Interactive()
	addStackFlag, readStackFlag := flags.Stack("iterate all branches in the current stack")
	addVerboseFlag, readVerboseFlag := flags.Verbose()
	cmd := cobra.Command{
		Args: cobra.ArbitraryArgs,
		Long: cmdhelpers.Long(walkDesc, walkHelp),
		RunE: func(cmd *cobra.Command, args []string) error {
			allBranches, errAllBranches := readAllFlag(cmd)
			amend, errAmend := readAmendFlag(cmd)
			dryRun, errDryRun := readDryRunFlag(cmd)
			interactive, errInteractive := readInteractiveFlag(cmd)
			stack, errStack := readStackFlag(cmd)
			verbose, errVerbose := readVerboseFlag(cmd)
			if err := cmp.Or(errAllBranches, errAmend, errDryRun, errInteractive, errStack, errVerbose); err != nil {
				return err
			}
			cliConfig := cliconfig.New(cliconfig.NewArgs{
				AutoResolve:       None[configdomain.AutoResolve](),
				AutoSync:          None[configdomain.AutoSync](),
				BrowserEnabled:    None[browserdomain.BrowserEnabled](),
				BrowserExecutable: None[browserdomain.BrowserExecutable](),
				Detached:          Some(configdomain.Detached(true)),
				DisplayTypes:      None[configdomain.DisplayTypes](),
				DryRun:            dryRun,
				IgnoreUncommitted: None[configdomain.IgnoreUncommitted](),
				Interactive:       interactive,
				Order:             None[configdomain.Order](),
				PushBranches:      None[configdomain.PushBranches](),
				Stash:             None[configdomain.Stash](),
				Verbose:           verbose,
			})
			return executeWalk(executeWalkArgs{
				allBranches: allBranches,
				amend:       amend,
				argv:        args,
				cliConfig:   cliConfig,
				stack:       stack,
			})
		},
		Short: walkDesc,
		Use:   walkCmd,
	}
	addAllFlag(&cmd)
	addAmendFlag(&cmd)
	addDryRunFlag(&cmd)
	addInteractiveFlag(&cmd)
	addStackFlag(&cmd)
	addVerboseFlag(&cmd)
	return &cmd
}

func walkProgram(args []string, amend configdomain.Amend, data walkData) program.Program {
	prog := NewMutable(&program.Program{})
	hasCall, executable, callArgs := parseArgs(args)
	if amend && len(data.branchesToWalk) > 0 {
		prog.Value.Add(&opcodes.ValidateCleanWorktreeForAmend{
			BeforeFirstCheckout: true,
			Branch:              data.initialBranch,
		})
	}
	for _, branchToWalk := range data.branchesToWalk {
		prog.Value.Add(&opcodes.CheckoutIfNeeded{Branch: branchToWalk})
		if hasCall {
			command := &opcodes.ExecuteShellCommand{
				Args:       callArgs,
				Executable: executable,
			}
			if amend {
				prog.Value.Add(
					&opcodes.ValidateCleanWorktreeForAmend{
						BeforeFirstCheckout: false,
						Branch:              branchToWalk,
					},
					command,
					&opcodes.CommitAmendIfNeeded{Branch: branchToWalk},
				)
			} else {
				prog.Value.Add(command, &opcodes.ExitToShellIfUncommittedChanges{})
			}
		} else {
			prog.Value.Add(
				&opcodes.ExitToShell{},
			)
		}
		prog.Value.Add(
			&opcodes.ProgramEndOfBranch{},
		)
	}
	prog.Value.Add(
		&opcodes.CheckoutIfNeeded{
			Branch: data.initialBranch,
		},
		&opcodes.MessageQueue{
			Message: messages.WalkDone,
		},
	)
	cmdhelpers.Wrap(prog, cmdhelpers.WrapOptions{
		DryRun:                   data.config.NormalConfig.DryRun,
		InitialStashSize:         data.stashSize,
		PreviousBranchCandidates: []Option[gitdomain.LocalBranchName]{data.previousBranch},
		RunInGitRoot:             true,
		StashOpenChanges:         data.hasOpenChanges,
	})
	return optimizer.Optimize(prog.Immutable())
}
