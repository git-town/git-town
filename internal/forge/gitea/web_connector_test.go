package gitea_test

import (
	"testing"

	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	"github.com/git-town/git-town/v24/internal/forge/gitea"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/shoenig/test/must"
)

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
		connector := gitea.WebConnector{
			Hostname:     "gitea.com",
			Organization: "org",
			Repository:   "repo",
		}
		have := connector.NewProposalURL(forgedomain.CreateProposalArgs{
			Branch:        "feature",
			MainBranch:    "main",
			ParentBranch:  "parent",
			ProposalBody:  forgedomain.NewProposalBodyOpt("body"),
			ProposalTitle: Some(forgedomain.ProposalTitle("title")),
		})
		must.EqOp(t, "https://gitea.com/org/repo/compare/parent...feature", have)
		draftHave := connector.NewProposalURL(forgedomain.CreateProposalArgs{
			Branch:        "feature",
			Draft:         true,
			MainBranch:    "main",
			ParentBranch:  "parent",
			ProposalBody:  None[forgedomain.ProposalBody](),
			ProposalTitle: Some(forgedomain.ProposalTitle("title")),
		})
		must.EqOp(t, "https://gitea.com/org/repo/compare/parent...feature?title=WIP%3A+title", draftHave)
		draftWithoutTitleHave := connector.NewProposalURL(forgedomain.CreateProposalArgs{
			Branch:        "feature",
			Draft:         true,
			MainBranch:    "main",
			ParentBranch:  "parent",
			ProposalBody:  None[forgedomain.ProposalBody](),
			ProposalTitle: None[forgedomain.ProposalTitle](),
		})
		must.EqOp(t, "https://gitea.com/org/repo/compare/parent...feature?title=WIP%3A+feature", draftWithoutTitleHave)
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
