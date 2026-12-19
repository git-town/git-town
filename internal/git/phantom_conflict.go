package git

import (
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	. "github.com/git-town/git-town/v24/pkg/prelude"
)

// PhantomConflict describes a file within an unresolved merge conflict that experiences a phantom merge conflict.
type PhantomConflict struct {
	FilePath   string
	Resolution gitdomain.ConflictResolution
	Type       gitdomain.PhantomConflictType
}

func DetectPhantomMergeConflicts(conflictInfos []MergeConflict, parentBranchOpt Option[gitdomain.LocalBranchName], rootBranch gitdomain.LocalBranchName) []PhantomConflict {
	parentBranch, hasParentBranch := parentBranchOpt.Get()
	if !hasParentBranch || parentBranch == rootBranch {
		// branches that don't have a parent or whose parent is the root branch cannot have phantom merge conflicts
		return []PhantomConflict{}
	}
	result := []PhantomConflict{}
	for _, conflictInfo := range conflictInfos {
		initialParentInfo, hasInitialParentInfo := conflictInfo.Parent.Get()
		currentInfo, hasCurrentInfo := conflictInfo.Current.Get()
		if !hasInitialParentInfo || !hasCurrentInfo || currentInfo.Permission != initialParentInfo.Permission {
			continue
		}
		if conflictInfo.Root.EqualSome(initialParentInfo) && conflictInfo.ParentBase.EqualSome(initialParentInfo) {
			// root and parent have the exact same version of the file,
			// and the current branch already contains this version of the file --> this is a phantom merge conflict
			result = append(result, PhantomConflict{
				FilePath:   currentInfo.FilePath,
				Resolution: gitdomain.ConflictResolutionOurs,
				Type:       gitdomain.PhantomConflictTypeParentMatchesRoot,
			})
		}
	}
	return result
}
