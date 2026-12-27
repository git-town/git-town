package connector

import (
	"github.com/git-town/git-town/tools/stats_release/data"
	"github.com/google/go-github/v58/github"
)

func (self Connector) IssuesParticipants(issues []*github.Issue, issueType string) data.Users {
	result := data.NewUsers()
	total := len(issues)
	for i, issue := range issues {
		result.Add(issueAuthor(*issue))
		for _, reaction := range self.IssueReactions(issue, issueType, i+1, total) {
			result.Add(reactionAuthor(*reaction))
		}
		for _, comment := range self.IssueComments(issue) {
			result.Add(commentAuthor(*comment))
			for _, reaction := range self.CommentReactions(*comment) {
				result.Add(reactionAuthor(*reaction))
			}
		}
	}
	return result
}
