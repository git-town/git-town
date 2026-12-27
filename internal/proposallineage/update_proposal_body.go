package proposallineage

import (
	"strings"

	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
)

const (
	stackMarker = "<!-- branch-stack -->"
	stackStart  = "<!-- branch-stack-start -->"
	stackEnd    = "<!-- branch-stack-end -->"
)

func UpdateProposalBody(body forgedomain.ProposalBody, lineageSection string) forgedomain.ProposalBody {
	bodyStr := body.String()
	wrappedLineage := stackStart + "\n" + lineageSection + "\n" + stackEnd + "\n"

	// check for existing lineage section
	before, after, hasStart := strings.Cut(bodyStr, stackStart)
	if hasStart {
		_, suffix, hasEnd := strings.Cut(after, stackEnd)
		if hasEnd {
			suffix = strings.TrimPrefix(suffix, "\n")
			return forgedomain.ProposalBody(before + wrappedLineage + suffix)
		}
	}

	// here there is no lineage section, check for stack marker
	stackIdx := strings.Index(bodyStr, stackMarker)
	if stackIdx != -1 {
		// Insert lineage after the marker
		markerLineEnd := stackIdx + len(stackMarker)
		if markerLineEnd < len(bodyStr) && bodyStr[markerLineEnd] == '\n' {
			markerLineEnd++
		}
		return forgedomain.ProposalBody(bodyStr[:markerLineEnd] + wrappedLineage + bodyStr[markerLineEnd:])
	}

	// here there are no markers at all
	if bodyStr == "" {
		// empty body: just return the lineage section
		return forgedomain.ProposalBody(wrappedLineage)
	}

	// here the body is text without markers
	return forgedomain.ProposalBody(bodyStr + "\n\n" + wrappedLineage)
}
