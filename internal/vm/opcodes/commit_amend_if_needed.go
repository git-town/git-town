package opcodes

import (
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/vm/shared"
)

// CommitAmendIfNeeded stages open changes and amends the current commit.
type CommitAmendIfNeeded struct {
	Branch gitdomain.LocalBranchName
}

func (self *CommitAmendIfNeeded) Run(args shared.RunArgs) error {
	// The command ran only in simulation, so existing changes are unrelated.
	if args.Config.Value.NormalConfig.DryRun {
		return nil
	}
	if err := ValidateWalkAmendBranch(args.Git, args.Backend, self.Branch); err != nil {
		return err
	}
	hasChanges, err := args.Git.HasUncommittedChangesIgnoringSubmoduleWorktrees(args.Backend)
	if err != nil || !hasChanges {
		return err
	}
	if err := args.Git.StageFiles(args.Frontend, "."); err != nil {
		return err
	}
	return args.Git.AmendCommit(args.Frontend)
}
