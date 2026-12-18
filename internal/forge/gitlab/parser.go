package gitlab

import (
	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/gohacks/stringss"
	gitlab "gitlab.com/gitlab-org/api/client-go"
)

func parseMergeRequest(mergeRequest *gitlab.BasicMergeRequest) forgedomain.ProposalData {
	return forgedomain.ProposalData{
		Active:       mergeRequest.State == "opened",
		MergeWithAPI: true,
		Number:       forgedomain.ProposalNumber(mergeRequest.IID),
		Source:       gitdomain.LocalBranchNameOrPanic(stringss.Trimmed(mergeRequest.SourceBranch)), // we can assume the GitLab API provides correct strings
		Target:       gitdomain.LocalBranchNameOrPanic(stringss.Trimmed(mergeRequest.TargetBranch)), // we can assume the GitLab API provides correct strings
		Title:        forgedomain.ProposalTitle(mergeRequest.Title),
		Body:         forgedomain.NewProposalBodyOpt(mergeRequest.Description),
		URL:          mergeRequest.WebURL,
	}
}
