package forgedomain

import (
	"strings"

	"github.com/git-town/git-town/v24/internal/gohacks/stringss"
	. "github.com/git-town/git-town/v24/pkg/prelude"
)

// ProposalTitle is the title of a proposal
type ProposalTitle stringss.Trimmed

func NewProposalTitleOpt(titleOpt Option[string]) Option[ProposalTitle] {
	if title, hasTitle := titleOpt.Get(); hasTitle {
		return Some(ProposalTitle(title))
	}
	return None[ProposalTitle]()
}

// AddPrefix returns a new ProposalTitle with the given prefix prepended.
// If the title already starts with the prefix (ignoring case), it returns the title unchanged.
func (self ProposalTitle) AddPrefix(prefix string) ProposalTitle {
	text := self.String()
	if len(text) >= len(prefix) && strings.EqualFold(text[:len(prefix)], prefix) {
		return self
	}
	return ProposalTitle(prefix + " " + text)
}

// String implements the fmt.Stringer interface.
func (self ProposalTitle) String() string {
	return string(self)
}
