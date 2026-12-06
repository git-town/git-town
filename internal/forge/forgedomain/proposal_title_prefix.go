package forgedomain

import (
	"strings"

	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	. "github.com/git-town/git-town/v24/pkg/prelude"
)

// PrependProposalTitlePrefix prepends the given prefix to the given proposal title.
// If no title is given, it uses the branch name as the title.
// If the title already starts with the prefix (ignoring case), it returns the title unchanged.
func PrependProposalTitlePrefix(title Option[gitdomain.ProposalTitle], prefix string, branch gitdomain.LocalBranchName) gitdomain.ProposalTitle {
	titleText := title.GetOr(gitdomain.ProposalTitle(branch.String()))
	text := titleText.String()
	if len(text) >= len(prefix) && strings.EqualFold(text[:len(prefix)], prefix) {
		return titleText
	}
	return gitdomain.ProposalTitle(prefix + " " + titleText.String())
}
