package ship

import (
	"slices"

	"github.com/git-town/git-town/v24/internal/cmd/sync"
	"github.com/git-town/git-town/v24/internal/config"
	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/vm/program"
	. "github.com/git-town/git-town/v24/pkg/prelude"
)

// a descendent of the branch to ship that still contains the commits of the branch to ship
type descendentToRebase struct {
	branchInfo      gitdomain.BranchInfo
	commitsToRemove gitdomain.Location // the old version of the parent branch
	name            gitdomain.LocalBranchName
	rebaseOnto      gitdomain.LocalBranchName // the new parent branch
}

// canRemoveShippedCommits indicates whether "git town ship" can remove the commits of a shipped ancestor from the given branch.
func canRemoveShippedCommits(branch gitdomain.LocalBranchName, branchInfo gitdomain.BranchInfo, config config.ValidatedConfig) bool {
	switch branchInfo.SyncStatus {
	case
		gitdomain.SyncStatusAhead,
		gitdomain.SyncStatusBehind,
		gitdomain.SyncStatusLocalOnly,
		gitdomain.SyncStatusUpToDate:
	case
		gitdomain.SyncStatusDeletedAtRemote,
		gitdomain.SyncStatusNotInSync,
		gitdomain.SyncStatusOtherWorktree,
		gitdomain.SyncStatusRemoteOnly:
		return false
	}
	switch config.BranchType(branch) {
	case
		configdomain.BranchTypeFeatureBranch,
		configdomain.BranchTypeParkedBranch:
		return config.NormalConfig.SyncFeatureStrategy == configdomain.SyncFeatureStrategyRebase
	case configdomain.BranchTypePrototypeBranch:
		return config.NormalConfig.SyncPrototypeStrategy == configdomain.SyncPrototypeStrategyRebase
	case
		configdomain.BranchTypeContributionBranch,
		configdomain.BranchTypeMainBranch,
		configdomain.BranchTypeObservedBranch,
		configdomain.BranchTypePerennialBranch:
	}
	return false
}

// determineDescendentsToRebase provides the descendents of the branch to ship, parents before their children,
// from which "git town ship" should remove the shipped commits.
func determineDescendentsToRebase(data sharedShipData) []descendentToRebase {
	lineage := data.config.NormalConfig.Lineage
	descendents := lineage.Descendants(data.branchToShip, data.config.NormalConfig.Order)
	result := make([]descendentToRebase, 0, len(descendents))
	rebasedBranches := make(gitdomain.LocalBranchNames, 0, len(descendents))
	for _, descendent := range descendents {
		branchInfo, hasBranchInfo := data.branchesSnapshot.Branches.FindByLocalName(descendent).Get()
		if !hasBranchInfo || !canRemoveShippedCommits(descendent, *branchInfo, data.config) {
			continue
		}
		parent := lineage.Parent(descendent).GetOr(data.branchToShip)
		commitsToRemove := parent.Location()
		rebaseOnto := parent
		if parent == data.branchToShip {
			rebaseOnto = data.targetBranchName
		} else {
			if !slices.Contains(rebasedBranches, parent) {
				// the parent keeps the shipped commits --> this branch must keep them as well
				continue
			}
			// the parent has already been rebased at this point --> remove the commits it had before that
			if parentInfo, hasParentInfo := data.branchesSnapshot.Branches.FindByLocalName(parent).Get(); hasParentInfo {
				commitsToRemove = parentInfo.GetLocalOrRemoteSHA().Location()
			}
		}
		rebasedBranches = append(rebasedBranches, descendent)
		result = append(result, descendentToRebase{
			branchInfo:      *branchInfo,
			commitsToRemove: commitsToRemove,
			name:            descendent,
			rebaseOnto:      rebaseOnto,
		})
	}
	return result
}

// removeShippedCommits removes the commits of the shipped branch from the given descendents.
// Without this, the next sync would rebase these commits onto the squashed commit that contains the same changes.
func removeShippedCommits(prog Mutable[program.Program], descendents []descendentToRebase, config config.ValidatedConfig) {
	for _, descendent := range descendents {
		sync.RemoveAncestorCommits(sync.RemoveAncestorCommitsArgs{
			Ancestor:          descendent.commitsToRemove,
			Branch:            descendent.name,
			HasTrackingBranch: descendent.branchInfo.HasTrackingBranch() && config.NormalConfig.Offline.IsOnline(),
			Program:           prog,
			PushBranches:      config.NormalConfig.PushBranches,
			RebaseOnto:        descendent.rebaseOnto.BranchName(),
		})
	}
}
