package connector

import (
	"fmt"
	"strconv"

	"github.com/git-town/git-town/tools/stats_release/console"
	"github.com/git-town/git-town/v24/pkg/asserts"
	"github.com/google/go-github/v58/github"
)

// loads all issues and pull requests closed since the given date
func (self Connector) ClosedIssues(date string) ClosedResult {
	query := fmt.Sprintf("repo:%s/%s closed:>=%s", org, repo, date)
	fmt.Printf("loading issues and pull requests closed since %s ", date)
	issues := []*github.Issue{}
	pullRequests := []*github.Issue{}
	for page := 1; ; page++ {
		results, response := asserts.NoError2(self.client.Search.Issues(self.context, query, &github.SearchOptions{
			Order:   "asc",
			Page:    page,
			PerPage: pageSize,
			Sort:    "closed",
		}))
		fmt.Print(".")
		for _, issue := range results.Issues {
			if issue.IsPullRequest() {
				pullRequests = append(pullRequests, issue)
			} else {
				issues = append(issues, issue)
			}
		}
		if response.NextPage == 0 {
			break
		}
	}
	fmt.Printf(" %s issues, %s pull requests\n", console.Green.Styled(strconv.Itoa(len(issues))), console.Green.Styled(strconv.Itoa(len(pullRequests))))
	return ClosedResult{
		Issues:       issues,
		PullRequests: pullRequests,
	}
}

// ClosedResult describes the issues and pull requests that are closed since the given date.
type ClosedResult struct {
	Issues       []*github.Issue
	PullRequests []*github.Issue
}
