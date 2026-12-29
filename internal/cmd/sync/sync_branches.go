package sync

import (
	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/vm/opcodes"
)

// BranchesProgram syncs all given branches.
func BranchesProgram(branchesToSync configdomain.BranchesToSync, args BranchProgramArgs) {
	for _, branchToSync := range branchesToSync {
		if localBranchName, hasLocalBranch := branchToSync.BranchInfo.LocalName().Get(); hasLocalBranch {
			BranchProgram(localBranchName, branchToSync.BranchInfo, branchToSync.FirstCommitMessage, args)
		}
	}
	for _, branchToDelete := range args.BranchesToDelete.Value.Values() {
		// Git cannot delete a branch that is active in another worktree.
		// That branch gets deleted when syncing in the worktree that has it checked out.
		// Until then it keeps its place in the lineage, but its children move to its parent.
		if branchInfo, has := args.BranchInfos.FindByLocalName(branchToDelete).Get(); has && branchInfo.SyncStatus == gitdomain.SyncStatusOtherWorktree {
			reparentChildren(branchToDelete, args)
			continue
		}
		args.Program.Value.Add(
			&opcodes.BranchLocalDelete{Branch: branchToDelete},
			&opcodes.LineageBranchRemove{Branch: branchToDelete},
		)
	}
}
