package gitea_test

import (
	"testing"

	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	"github.com/git-town/git-town/v24/internal/forge/gitea"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/shoenig/test/must"
)

func NewProposalTitleOpt(titleOpt Option[string]) Option[forgedomain.ProposalTitle] {
	if title, hasTitle := titleOpt.Get(); hasTitle {
		return Some(forgedomain.ProposalTitle(title))
	}
	return None[forgedomain.ProposalTitle]()
}

//nolint:paralleltest  // mocks HTTP
func TestGitea(t *testing.T) {

	t.Run("DefaultProposalMessage", func(t *testing.T) {
		t.Run("without body", func(t *testing.T) {
			give := forgedomain.ProposalData{
				Body:   None[forgedomain.ProposalBody](),
				Number: 123,
				Title:  "my title",
			}
			want := "my title (#123)"
			connector := gitea.WebConnector{}
			have := connector.DefaultProposalMessage(give)
			must.EqOp(t, want, have)
		})
		t.Run("with body", func(t *testing.T) {
			give := forgedomain.ProposalData{
				Body:   forgedomain.NewProposalBodyOpt("body"),
				Number: 123,
				Title:  "my title",
			}
			want := "my title (#123)\n\nbody"
			connector := gitea.WebConnector{}
			have := connector.DefaultProposalMessage(give)
			must.EqOp(t, want, have)
		})
	})

	t.Run("NewProposalURL", func(t *testing.T) {
		tests := []struct {
			draft forgedomain.ProposalDraft
			title Option[string]
			want  string
		}{
			{draft: false, title: Some("title"), want: "https://gitea.com/org/repo/compare/parent...feature"},
			{draft: true, title: Some("title"), want: "https://gitea.com/org/repo/compare/parent...feature?title=WIP%3A+title"},
			{draft: true, title: None[string](), want: "https://gitea.com/org/repo/compare/parent...feature?title=WIP%3A+feature"},
		}
		connector := gitea.WebConnector{
			Hostname:     "gitea.com",
			Organization: "org",
			Repository:   "repo",
		}
		for _, test := range tests {
			have := connector.NewProposalURL(forgedomain.CreateProposalArgs{
				Branch:        "feature",
				Draft:         test.draft,
				MainBranch:    "main",
				ParentBranch:  "parent",
				ProposalBody:  None[forgedomain.ProposalBody](),
				ProposalTitle: NewProposalTitleOpt(test.title),
			})
			must.EqOp(t, test.want, have)
		}
	})

	t.Run("RepositoryURL", func(t *testing.T) {
		connector := gitea.WebConnector{
			Hostname:     "gitea.com",
			Organization: "org",
			Repository:   "repo",
		}
		have := connector.RepositoryURL()
		must.EqOp(t, "https://gitea.com/org/repo", have)
	})
}
