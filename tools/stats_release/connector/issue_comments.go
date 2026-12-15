package connector

import (
	"github.com/git-town/git-town/v24/pkg/asserts"
	"github.com/google/go-github/v58/github"
)

func (self Connector) IssueComments(issue *github.Issue) []*github.IssueComment {
	comments, _ := asserts.NoError2(self.client.Issues.ListComments(self.context, org, repo, *issue.Number, nil))
	return comments
}
