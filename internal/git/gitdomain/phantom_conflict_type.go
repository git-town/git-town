package gitdomain

// PhantomConflictType describes the rule by which Git Town classified a merge conflict as a phantom merge conflict.
type PhantomConflictType string

func (self PhantomConflictType) String() string {
	return string(self)
}

const (
	// PhantomConflictTypeParentMatchesRoot means the parent and root branch have the same version of the file,
	// and the current branch has this version in its reflog.
	PhantomConflictTypeParentMatchesRoot PhantomConflictType = "parent-matches-root"
)
