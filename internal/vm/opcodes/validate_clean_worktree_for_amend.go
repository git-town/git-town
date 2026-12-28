package opcodes

import (
	"errors"
	"fmt"

	"github.com/git-town/git-town/v24/internal/git"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/messages"
	"github.com/git-town/git-town/v24/internal/subshell/subshelldomain"
	"github.com/git-town/git-town/v24/internal/vm/shared"
)

// ValidateCleanWorktreeForAmend prevents an amendment walk from carrying unrelated changes into a commit.
type ValidateCleanWorktreeForAmend struct {
	BeforeFirstCheckout bool
	Branch              gitdomain.LocalBranchName
}

func (self *ValidateCleanWorktreeForAmend) Run(args shared.RunArgs) error {
	if args.Config.Value.NormalConfig.DryRun {
		return nil
	}
	if err := ValidateWalkAmendBranch(args.Git, args.Backend, self.Branch); err != nil {
		return err
	}
	hasChanges, err := args.Git.HasUncommittedChangesIgnoringSubmoduleWorktrees(args.Backend)
	if err != nil {
		return err
	}
	if hasChanges {
		return errors.New(messages.WalkAmendRequiresCleanWorktree)
	}
	return nil
}

// ValidateWalkAmendBranch checks the actual checkout before operating on an amendment branch.
func ValidateWalkAmendBranch(gitCommands git.Commands, backend subshelldomain.RunnerQuerier, branch gitdomain.LocalBranchName) error {
	currentBranch, err := gitCommands.CurrentBranchFromHEAD(backend)
	if err != nil {
		return err
	}
	if !currentBranch.EqualSome(branch) {
		return fmt.Errorf(messages.WalkAmendBranchNotCheckedOut, branch)
	}
	if gitCommands.HasMergeInProgress(backend) {
		return errors.New(messages.WalkAmendMergeInProgress)
	}
	return nil
}
