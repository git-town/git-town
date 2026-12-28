package opcodes

import (
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/vm/shared"
)

// RebaseOntoRemoveDeleted rebases the current branch against the target branch, while moving the target branch onto the Onto branch.
type RebaseOntoRemoveDeleted struct {
	BranchToRebaseOnto gitdomain.LocalBranchName
	CommitsToRemove    gitdomain.BranchName
}

func (self *RebaseOntoRemoveDeleted) Abort() []shared.Opcode {
	return []shared.Opcode{
		&RebaseAbort{},
	}
}

func (self *RebaseOntoRemoveDeleted) Continue() []shared.Opcode {
	return []shared.Opcode{
		&RebaseContinueIfNeeded{},
	}
}

func (self *RebaseOntoRemoveDeleted) Run(args shared.RunArgs) error {
	return args.Git.RebaseOnto(args.Frontend, self.BranchToRebaseOnto.Location(), self.CommitsToRemove.Location())
}
