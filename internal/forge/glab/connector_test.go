package glab_test

import (
	"errors"
	"testing"

	"github.com/git-town/git-town/v24/internal/browser/browserdomain"
	"github.com/git-town/git-town/v24/internal/cli/clidomain"
	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	"github.com/git-town/git-town/v24/internal/forge/glab"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/shoenig/test/must"
)

func TestConnectorCreateProposal(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		body           Option[gitdomain.ProposalBody]
		browserEnabled browserdomain.BrowserEnabled
		title          Option[gitdomain.ProposalTitle]
		want           []string
	}{
		"draft": {
			title: Some(gitdomain.ProposalTitle("my title")),
			body:  Some(gitdomain.ProposalBody("my body")),
			want:  []string{"glab", "mr", "create", "--source-branch=feature", "--target-branch=main", "--draft", "--title=my title", "--description=my body", "--yes"},
		},
		"draft without title and body in the browser": {
			browserEnabled: true,
			want:           []string{"glab", "mr", "create", "--source-branch=feature", "--target-branch=main", "--draft", "--fill", "--web"},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			frontend := &recordingRunner{}
			connector := glab.Connector{
				BrowserEnabled: tt.browserEnabled,
				Frontend:       frontend,
			}
			err := connector.CreateProposal(forgedomain.CreateProposalArgs{
				Branch:        "feature",
				Draft:         true,
				Interactive:   clidomain.Interactive(""),
				MainBranch:    "main",
				ParentBranch:  "main",
				ProposalBody:  tt.body,
				ProposalTitle: tt.title,
			})
			must.NoError(t, err)
			must.Eq(t, [][]string{tt.want}, frontend.calls)
		})
	}
}

func TestParseStatusOutput(t *testing.T) {
	t.Parallel()

	t.Run("logged into gitlab.com with correct scopes", func(t *testing.T) {
		t.Parallel()
		give := `
	gitlab.com
  ✓ Logged in to gitlab.com as kev.lar (/home/kevlar/.config/glab-cli/config.yml)
  ✓ Git operations for gitlab.com configured to use ssh protocol.
  ✓ API calls for gitlab.com are made over https protocol.
  ✓ REST API Endpoint: https://gitlab.com/api/v4/
  ✓ GraphQL Endpoint: https://gitlab.com/api/graphql/
  ✓ Token: **************************`[1:]
		have := glab.ParsePermissionsOutput(give)
		want := forgedomain.VerifyCredentialsResult{
			AuthenticatedUser:   Some("kev.lar"),
			AuthenticationError: nil,
			AuthorizationError:  nil,
		}
		must.Eq(t, want, have)
	})

	t.Run("not logged in", func(t *testing.T) {
		t.Parallel()
		give := `
gitlab.com
  x gitlab.com: API call failed: GET https://gitlab.com/api/v4/user: 401 {message: 401 Unauthorized}
  ✓ Git operations for gitlab.com configured to use ssh protocol.
  ✓ API calls for gitlab.com are made over https protocol.
  ✓ REST API Endpoint: https://gitlab.com/api/v4/
  ✓ GraphQL Endpoint: https://gitlab.com/api/graphql/
  ! No token provided in configuration file.

x could not authenticate to one or more of the configured GitLab instances.`[1:]
		have := glab.ParsePermissionsOutput(give)
		want := forgedomain.VerifyCredentialsResult{
			AuthenticatedUser:   None[string](),
			AuthenticationError: errors.New("not logged in"),
			AuthorizationError:  nil,
		}
		must.Eq(t, want, have)
	})
}

type recordingRunner struct {
	calls [][]string
}

func (self *recordingRunner) Run(executable string, args ...string) error {
	call := append([]string{executable}, args...)
	self.calls = append(self.calls, call)
	return nil
}

func (self *recordingRunner) RunWithEnv(_ []string, executable string, args ...string) error {
	return self.Run(executable, args...)
}
