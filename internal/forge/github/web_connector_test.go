package github_test

import (
	"testing"

	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	"github.com/git-town/git-town/v24/internal/forge/github"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/git/giturl"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/shoenig/test/must"
)

func TestWebConnector(t *testing.T) {
	t.Parallel()

	t.Run("DefaultProposalMessage", func(t *testing.T) {
		t.Parallel()
		t.Run("without body", func(t *testing.T) {
			t.Parallel()
			connector := github.WebConnector{}
			give := forgedomain.ProposalData{
				Number: 123,
				Title:  "my title",
			}
			have := connector.DefaultProposalMessage(give)
			want := "my title (#123)"
			must.EqOp(t, want, have)
		})
		t.Run("with body", func(t *testing.T) {
			t.Parallel()
			connector := github.WebConnector{}
			give := forgedomain.ProposalData{
				Body:   forgedomain.NewProposalBodyOpt("body"),
				Number: 123,
				Title:  "my title",
			}
			have := connector.DefaultProposalMessage(give)
			want := "my title (#123)\n\nbody"
			must.EqOp(t, want, have)
		})
	})

	t.Run("NewProposalURL", func(t *testing.T) {
		t.Parallel()
		tests := map[string]struct {
			body   Option[forgedomain.ProposalBody]
			branch gitdomain.LocalBranchName
			parent gitdomain.LocalBranchName
			title  Option[forgedomain.ProposalTitle]
			want   string
		}{
			"top-level branch": {
				branch: "feature",
				parent: "main",
				title:  None[forgedomain.ProposalTitle](),
				body:   None[forgedomain.ProposalBody](),
				want:   "https://github.com/organization/repo/compare/main...feature?expand=1",
			},
			"stacked change": {
				branch: "feature-3",
				parent: "feature-2",
				title:  None[forgedomain.ProposalTitle](),
				body:   None[forgedomain.ProposalBody](),
				want:   "https://github.com/organization/repo/compare/feature-2...feature-3?expand=1",
			},
			"special characters in branch name": {
				branch: "feature-#",
				parent: "main",
				title:  None[forgedomain.ProposalTitle](),
				body:   None[forgedomain.ProposalBody](),
				want:   "https://github.com/organization/repo/compare/main...feature-%23?expand=1",
			},
			"provide title and body": {
				branch: "feature-#",
				parent: "main",
				title:  Some(forgedomain.ProposalTitle("my title")),
				body:   forgedomain.NewProposalBodyOpt("my body"),
				want:   "https://github.com/organization/repo/compare/main...feature-%23?expand=1&title=my+title&body=my+body",
			},
			"provide title only": {
				branch: "feature-#",
				parent: "main",
				title:  Some(forgedomain.ProposalTitle("my title")),
				body:   None[forgedomain.ProposalBody](),
				want:   "https://github.com/organization/repo/compare/main...feature-%23?expand=1&title=my+title",
			},
			"provide body only": {
				branch: "feature-#",
				parent: "main",
				title:  None[forgedomain.ProposalTitle](),
				body:   forgedomain.NewProposalBodyOpt("my body"),
				want:   "https://github.com/organization/repo/compare/main...feature-%23?expand=1&body=my+body",
			},
		}
		for name, tt := range tests {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				connector := github.WebConnector{
					Hostname:     "github.com",
					Organization: "organization",
					Repository:   "repo",
				}
				have := connector.NewProposalURL(forgedomain.CreateProposalArgs{
					Branch:        tt.branch,
					MainBranch:    "main",
					ParentBranch:  tt.parent,
					ProposalBody:  tt.body,
					ProposalTitle: tt.title,
				}, None[giturl.Parts]())
				must.EqOp(t, tt.want, have)
			})
		}
		t.Run("forks", func(t *testing.T) {
			t.Parallel()
			tests := map[string]struct {
				host     string
				main     gitdomain.LocalBranchName
				parent   gitdomain.LocalBranchName
				upstream string
				want     string
			}{
				"configured main differs from the forge default": {
					host:     "github.com",
					main:     "main-legacy",
					parent:   "main-legacy",
					upstream: "git@github.com:organization/repo.git",
					want:     "https://github.com/organization/repo/compare/main-legacy...contributor:renamed-repo:feat%2F%231?expand=1&title=my+title&body=my+body",
				},
				"default main branch": {
					host:     "github.com",
					main:     "main",
					parent:   "main",
					upstream: "https://github.com/organization/repo.git",
					want:     "https://github.com/organization/repo/compare/main...contributor:renamed-repo:feat%2F%231?expand=1&title=my+title&body=my+body",
				},
				"escaped parent branch": {
					host:     "github.com",
					main:     "release/#1",
					parent:   "release/#1",
					upstream: "ssh://git@github.com/organization/repo.git",
					want:     "https://github.com/organization/repo/compare/release%2F%231...contributor:renamed-repo:feat%2F%231?expand=1&title=my+title&body=my+body",
				},
				"GitHub Enterprise fork": {
					host:     "github.example.com",
					main:     "main-legacy",
					parent:   "main-legacy",
					upstream: "https://github.example.com/organization/repo.git",
					want:     "https://github.example.com/organization/repo/compare/main-legacy...contributor:renamed-repo:feat%2F%231?expand=1&title=my+title&body=my+body",
				},
				"stacked parent stays on fork": {
					host:     "github.com",
					main:     "main",
					parent:   "feature/parent",
					upstream: "https://github.com/organization/repo.git",
					want:     "https://github.com/contributor/renamed-repo/compare/feature%2Fparent...feat%2F%231?expand=1&title=my+title&body=my+body",
				},
				"upstream on another host": {
					host:     "github.com",
					main:     "main",
					parent:   "main",
					upstream: "https://gitlab.com/organization/repo.git",
					want:     "https://github.com/contributor/renamed-repo/compare/main...feat%2F%231?expand=1&title=my+title&body=my+body",
				},
			}
			for name, tt := range tests {
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					connector := github.WebConnector{
						Hostname:     tt.host,
						Organization: "contributor",
						Repository:   "renamed-repo",
					}
					have := connector.NewProposalURL(forgedomain.CreateProposalArgs{
						Branch:        "feat/#1",
						MainBranch:    tt.main,
						ParentBranch:  tt.parent,
						ProposalBody:  forgedomain.NewProposalBodyOpt("my body"),
						ProposalTitle: Some(forgedomain.ProposalTitle("my title")),
					}, giturl.Parse(tt.upstream))
					must.EqOp(t, tt.want, have)
				})
			}
		})
		t.Run("configured main branch differs from the forge default branch", func(t *testing.T) {
			t.Parallel()
			connector := github.WebConnector{
				Hostname:     "github.com",
				Organization: "organization",
				Repository:   "repo",
			}
			have := connector.NewProposalURL(forgedomain.CreateProposalArgs{
				Branch:       "feat/x",
				MainBranch:   "main-legacy",
				ParentBranch: "main-legacy",
			}, None[giturl.Parts]())
			must.EqOp(t, "https://github.com/organization/repo/compare/main-legacy...feat%2Fx?expand=1", have)
		})
	})

	t.Run("RepositoryURL", func(t *testing.T) {
		t.Parallel()
		connector := github.WebConnector{
			Hostname:     "github.com",
			Organization: "organization",
			Repository:   "repo",
		}
		have := connector.RepositoryURL()
		want := "https://github.com/organization/repo"
		must.EqOp(t, want, have)
	})
}
