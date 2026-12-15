package undo

import (
	"errors"
	"fmt"
	"os"

	"github.com/git-town/git-town/v24/internal/cli/print"
	"github.com/git-town/git-town/v24/internal/config"
	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	"github.com/git-town/git-town/v24/internal/git"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/gohacks"
	"github.com/git-town/git-town/v24/internal/gohacks/stringslice"
	"github.com/git-town/git-town/v24/internal/messages"
	"github.com/git-town/git-town/v24/internal/state/runstate"
	"github.com/git-town/git-town/v24/internal/subshell/subshelldomain"
	"github.com/git-town/git-town/v24/internal/vm/interpreter/lightinterpreter"
	. "github.com/git-town/git-town/v24/pkg/prelude"
)

type ExecuteArgs struct {
	Backend           subshelldomain.RunnerQuerier
	CommandsCounter   Mutable[gohacks.Counter]
	Config            config.ValidatedConfig
	ConfigDir         configdomain.RepoConfigDir
	Connector         Option[forgedomain.Connector]
	DetectedForgeType Option[forgedomain.DetectedForgeType]
	FinalMessages     stringslice.Collector
	Force             configdomain.Force
	Frontend          subshelldomain.Runner
	Git               git.Commands
	HasOpenChanges    bool
	InitialStashSize  gitdomain.StashSize
	RunState          runstate.RunState
}

// undoes the persisted runstate
func Execute(args ExecuteArgs) error {
	if args.RunState.DryRun {
		return nil
	}
	expectedBranch, commandStarted := args.RunState.PendingWalkAmendment()
	if branch, hasBranch := expectedBranch.Get(); hasBranch || args.RunState.IsBeforeFirstWalkAmendmentCheckout() {
		if args.Git.HasMergeInProgress(args.Backend) {
			return errors.New(messages.WalkAmendMergeInProgress)
		}
		if commandStarted {
			if err := discardWalkAmendmentChanges(args, branch); err != nil {
				return err
			}
			args.HasOpenChanges = false
		} else {
			hasChanges, err := args.Git.HasUncommittedChangesIgnoringSubmoduleWorktrees(args.Backend)
			if err != nil {
				return err
			}
			if hasChanges || args.HasOpenChanges {
				return errors.New(messages.UndoWalkAmendRequiresCleanWorktree)
			}
		}
	}
	program := CreateUndoForFinishedProgram(CreateUndoProgramArgs{
		Backend:        args.Backend,
		Config:         args.Config,
		DryRun:         args.RunState.DryRun,
		FinalMessages:  args.FinalMessages,
		Git:            args.Git,
		HasOpenChanges: args.HasOpenChanges,
		PushHook:       args.Config.NormalConfig.PushHook,
		RunState:       args.RunState,
	})
	lightinterpreter.Execute(lightinterpreter.ExecuteArgs{
		Backend:           args.Backend,
		BranchInfos:       args.RunState.BeginBranchesSnapshot.Branches,
		Config:            args.Config,
		Connector:         args.Connector,
		DetectedForgeType: args.DetectedForgeType,
		FinalMessages:     args.FinalMessages,
		Frontend:          args.Frontend,
		Git:               args.Git,
		Prog:              program,
	})
	runstatePath := runstate.NewRunstatePath(args.ConfigDir)
	err := os.Remove(runstatePath.String())
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf(messages.RunstateDeleteProblem, err)
	}
	print.Footer(args.Config.NormalConfig.Verbose, args.CommandsCounter.Immutable(), args.FinalMessages.Result())
	return nil
}

// discardWalkAmendmentChanges removes changes without creating a commit that
// would be missing from the branch snapshots used for the rest of undo.
func discardWalkAmendmentChanges(args ExecuteArgs, branch gitdomain.LocalBranchName) error {
	currentBranch, err := args.Git.CurrentBranchFromHEAD(args.Backend)
	if err != nil {
		return err
	}
	if !currentBranch.EqualSome(branch) {
		return fmt.Errorf(messages.UndoWalkAmendBranchNotCheckedOut, branch)
	}
	hasChanges, err := args.Git.HasUncommittedChangesIgnoringSubmoduleWorktrees(args.Backend)
	if err != nil || !hasChanges {
		return err
	}
	if !args.Force {
		return errors.New(messages.UndoWalkAmendDirty)
	}
	// Include untracked files left by a command that failed before staging.
	if err := args.Git.StageFiles(args.Frontend, "-A"); err != nil {
		return err
	}
	return args.Git.DiscardOpenChangesIgnoringSubmoduleWorktrees(args.Frontend)
}
