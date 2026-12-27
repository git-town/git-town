package gh_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/git-town/git-town/v24/internal/browser/browserdomain"
	"github.com/git-town/git-town/v24/internal/cli/clidomain"
	"github.com/git-town/git-town/v24/internal/cli/print"
	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	"github.com/git-town/git-town/v24/internal/forge/gh"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/gohacks/stringslice"
	"github.com/git-town/git-town/v24/internal/gohacks/stringss"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/shoenig/test/must"
)

func TestConnectorCreateProposal(t *testing.T) {
	t.Parallel()

	t.Run("draft", func(t *testing.T) {
		t.Parallel()
		frontend := &recordingRunner{}
		connector := newTestConnector(frontend)
		args := createProposalArgs()
		args.Draft = true
		args.Interactive = clidomain.Interactive("disabled for testing")
		args.ProposalTitle = Some(forgedomain.ProposalTitle("my title"))
		args.ProposalBody = Some(forgedomain.ProposalBody("my body"))
		err := connector.CreateProposal(args)
		must.NoError(t, err)
		must.Eq(t, [][]string{
			{"gh", "pr", "create", "--head=feature", "--base=main", "--draft", "--title=my title", "--body=my body"},
			{"gh", "pr", "view"},
		}, frontend.calls)
	})

	t.Run("missing body (interactive mode)", func(t *testing.T) {
		t.Parallel()
		frontend := &recordingRunner{}
		connector := newTestConnector(frontend)
		args := createProposalArgs()
		args.Interactive = clidomain.Interactive("")
		args.ProposalTitle = Some(forgedomain.ProposalTitle("my title"))
		args.ProposalBody = None[forgedomain.ProposalBody]()
		err := connector.CreateProposal(args)
		must.NoError(t, err)
		must.Eq(t, [][]string{
			{"gh", "pr", "create", "--head=feature", "--base=main", "--title=my title"},
			{"gh", "pr", "view"},
		}, frontend.calls)
	})

	t.Run("missing body (non-interactive mode)", func(t *testing.T) {
		t.Parallel()
		frontend := &recordingRunner{}
		connector := newTestConnector(frontend)
		args := createProposalArgs()
		args.Interactive = clidomain.Interactive("disabled for testing")
		args.ProposalTitle = Some(forgedomain.ProposalTitle("my title"))
		args.ProposalBody = None[forgedomain.ProposalBody]()
		err := connector.CreateProposal(args)
		must.NoError(t, err)
		must.Eq(t, [][]string{
			{"gh", "pr", "create", "--head=feature", "--base=main", "--title=my title", "--fill"},
			{"gh", "pr", "view"},
		}, frontend.calls)
	})

	t.Run("missing title (interactive mode)", func(t *testing.T) {
		t.Parallel()
		frontend := &recordingRunner{}
		connector := newTestConnector(frontend)
		args := createProposalArgs()
		args.Interactive = clidomain.Interactive("")
		args.ProposalTitle = None[forgedomain.ProposalTitle]()
		args.ProposalBody = Some(forgedomain.ProposalBody("my body"))
		err := connector.CreateProposal(args)
		must.NoError(t, err)
		must.Eq(t, [][]string{
			{"gh", "pr", "create", "--head=feature", "--base=main", "--body-file=<temp>", "--editor"},
			{"gh", "pr", "view"},
		}, frontend.calls)
		must.Eq(t, "my body", frontend.bodyFileContent)
		must.True(t, frontend.bodyFilePath != "")
		_, statErr := os.Stat(frontend.bodyFilePath)
		must.True(t, os.IsNotExist(statErr))
	})

	t.Run("missing title (non-interactive mode)", func(t *testing.T) {
		t.Parallel()
		frontend := &recordingRunner{}
		connector := newTestConnector(frontend)
		args := createProposalArgs()
		args.Interactive = clidomain.Interactive("disabled for testing")
		args.ProposalTitle = None[forgedomain.ProposalTitle]()
		args.ProposalBody = Some(forgedomain.ProposalBody("my body"))
		err := connector.CreateProposal(args)
		must.NoError(t, err)
		must.Eq(t, [][]string{
			{"gh", "pr", "create", "--head=feature", "--base=main", "--body=my body", "--fill"},
			{"gh", "pr", "view"},
		}, frontend.calls)
	})

	t.Run("missing title and body (interactive mode)", func(t *testing.T) {
		t.Parallel()
		frontend := &recordingRunner{}
		connector := newTestConnector(frontend)
		args := createProposalArgs()
		args.Interactive = clidomain.Interactive("")
		args.ProposalTitle = None[forgedomain.ProposalTitle]()
		args.ProposalBody = None[forgedomain.ProposalBody]()
		err := connector.CreateProposal(args)
		must.NoError(t, err)
		must.Eq(t, [][]string{
			{"gh", "pr", "create", "--head=feature", "--base=main"},
			{"gh", "pr", "view"},
		}, frontend.calls)
	})

	t.Run("missing title and body (non-interactive mode)", func(t *testing.T) {
		t.Parallel()
		frontend := &recordingRunner{}
		connector := newTestConnector(frontend)
		args := createProposalArgs()
		args.Interactive = clidomain.Interactive("disabled for testing")
		args.ProposalTitle = None[forgedomain.ProposalTitle]()
		args.ProposalBody = None[forgedomain.ProposalBody]()
		err := connector.CreateProposal(args)
		must.NoError(t, err)
		must.Eq(t, [][]string{
			{"gh", "pr", "create", "--head=feature", "--base=main", "--fill"},
			{"gh", "pr", "view"},
		}, frontend.calls)
	})

	t.Run("with title and body (interactive mode)", func(t *testing.T) {
		t.Parallel()
		frontend := &recordingRunner{}
		connector := newTestConnector(frontend)
		args := createProposalArgs()
		args.Interactive = clidomain.Interactive("")
		args.ProposalTitle = Some(forgedomain.ProposalTitle("my title"))
		args.ProposalBody = Some(forgedomain.ProposalBody("my body"))
		err := connector.CreateProposal(args)
		must.NoError(t, err)
		must.Eq(t, [][]string{
			{"gh", "pr", "create", "--head=feature", "--base=main", "--title=my title", "--body-file=<temp>", "--editor"},
			{"gh", "pr", "view"},
		}, frontend.calls)
		must.Eq(t, "my body", frontend.bodyFileContent)
		must.True(t, frontend.bodyFilePath != "")
		_, statErr := os.Stat(frontend.bodyFilePath)
		must.True(t, os.IsNotExist(statErr))
	})

	t.Run("with title and body (non-interactive mode)", func(t *testing.T) {
		t.Parallel()
		frontend := &recordingRunner{}
		connector := newTestConnector(frontend)
		args := createProposalArgs()
		args.Interactive = clidomain.Interactive("disabled for testing")
		args.ProposalTitle = Some(forgedomain.ProposalTitle("my title"))
		args.ProposalBody = Some(forgedomain.ProposalBody("my body"))
		err := connector.CreateProposal(args)
		must.NoError(t, err)
		must.Eq(t, [][]string{
			{"gh", "pr", "create", "--head=feature", "--base=main", "--title=my title", "--body=my body"},
			{"gh", "pr", "view"},
		}, frontend.calls)
	})
}

func TestConnectorCreateProposalCleansUpBodyFileWhenGhFails(t *testing.T) {
	t.Parallel()
	frontend := &recordingRunner{}
	frontend.err = errors.New("test error")
	connector := newTestConnector(frontend)
	args := createProposalArgs()
	args.Interactive = clidomain.InteractiveEnabled
	args.ProposalTitle = Some(forgedomain.ProposalTitle("my title"))
	args.ProposalBody = Some(forgedomain.ProposalBody("my body"))
	err := connector.CreateProposal(args)
	must.Error(t, err)
	must.Eq(t, [][]string{
		{"gh", "pr", "create", "--head=feature", "--base=main", "--title=my title", "--body-file=<temp>", "--editor"},
	}, frontend.calls)
	must.Eq(t, "my body", frontend.bodyFileContent)
	must.True(t, frontend.bodyFilePath != "")
	_, statErr := os.Stat(frontend.bodyFilePath)
	must.True(t, os.IsNotExist(statErr))
}

func TestConnectorSquashMergeProposal(t *testing.T) {
	t.Parallel()

	t.Run("multi-line message uses the first line as the subject and the rest as the body", func(t *testing.T) {
		t.Parallel()
		runner := &recordingRunner{}
		connector := gh.Connector{Frontend: runner}
		err := connector.SquashMergeProposal(forgedomain.ProposalNumber(1), Some(gitdomain.CommitMessage("my title\n\nmy body")))
		must.NoError(t, err)
		must.Eq(t, [][]string{{"gh", "pr", "merge", "--squash", "--subject=my title", "--body=my body", "1"}}, runner.calls)
	})

	t.Run("single-line message sends it as the commit subject", func(t *testing.T) {
		t.Parallel()
		runner := &recordingRunner{}
		connector := gh.Connector{Frontend: runner}
		err := connector.SquashMergeProposal(forgedomain.ProposalNumber(1), Some(gitdomain.CommitMessage("my title")))
		must.NoError(t, err)
		must.Eq(t, [][]string{{"gh", "pr", "merge", "--squash", "--subject=my title", "1"}}, runner.calls)
	})

	t.Run("without a commit message lets the forge choose it", func(t *testing.T) {
		t.Parallel()
		runner := &recordingRunner{}
		connector := gh.Connector{Frontend: runner}
		err := connector.SquashMergeProposal(forgedomain.ProposalNumber(1), None[gitdomain.CommitMessage]())
		must.NoError(t, err)
		must.Eq(t, [][]string{{"gh", "pr", "merge", "--squash", "1"}}, runner.calls)
	})
}

func TestParsePermissionsOutput(t *testing.T) {
	t.Parallel()

	t.Run("logged into github.com with correct scopes", func(t *testing.T) {
		t.Parallel()
		give := `
github.com
  ✓ Logged in to github.com account kevgo (keyring)
  - Active account: true
  - Git operations protocol: ssh
  - Token: gho_************************************
  - Token scopes: 'gist', 'read:org', 'repo'`[1:]
		have := gh.ParsePermissionsOutput(give)
		want := forgedomain.VerifyCredentialsResult{
			AuthenticatedUser:   Some("kevgo"),
			AuthenticationError: nil,
			AuthorizationError:  nil,
		}
		must.Eq(t, want, have)
	})

	t.Run("logged into github.com with missing scopes", func(t *testing.T) {
		t.Parallel()
		give := `
github.com
  ✓ Logged in to github.com account kevgo (keyring)
  - Active account: true
  - Git operations protocol: ssh
  - Token: gho_************************************
  - Token scopes: 'gist', 'read:org'`[1:]
		have := gh.ParsePermissionsOutput(give)
		want := forgedomain.VerifyCredentialsResult{
			AuthenticatedUser:   Some("kevgo"),
			AuthenticationError: nil,
			AuthorizationError:  errors.New(`cannot find "repo" scope: ['gist' 'read:org']`),
		}
		must.Eq(t, want, have)
	})

	t.Run("not logged in", func(t *testing.T) {
		t.Parallel()
		give := "You are not logged into any GitHub hosts. To log in, run: gh auth login"
		have := gh.ParsePermissionsOutput(give)
		want := forgedomain.VerifyCredentialsResult{
			AuthenticatedUser:   None[string](),
			AuthenticationError: errors.New("not logged in"),
			AuthorizationError:  nil,
		}
		must.Eq(t, want, have)
	})
}

func createProposalArgs() forgedomain.CreateProposalArgs {
	return forgedomain.CreateProposalArgs{
		Branch:         "feature",
		FrontendRunner: nil,
		MainBranch:     "main",
		ParentBranch:   "main",
		ProposalBody:   None[forgedomain.ProposalBody](),
		ProposalTitle:  None[forgedomain.ProposalTitle](),
	}
}

func newTestConnector(frontend *recordingRunner) gh.Connector {
	return gh.Connector{
		Backend:        proposalQuerier{},
		BrowserEnabled: browserdomain.BrowserEnabled(false),
		FinalMessages:  stringslice.NewCollector(),
		Frontend:       frontend,
		Log:            print.Logger{},
	}
}

type proposalQuerier struct{}

func (self proposalQuerier) Query(_ string, _ ...string) (string, error) {
	return `[{"baseRefName":"main","body":"body","headRefName":"feature","mergeable":"MERGEABLE","number":123,"title":"title","url":"https://github.com/git-town/git-town/pull/123"}]`, nil
}

func (self proposalQuerier) QueryTrim(_ string, _ ...string) (stringss.Trimmed, error) {
	return stringss.Trimmed(""), nil
}

func (self proposalQuerier) QueryZ(_ string, _ ...string) (stringss.ZeroDelineated, error) {
	return stringss.ZeroDelineated(""), nil
}

type recordingRunner struct {
	bodyFileContent string
	bodyFilePath    string
	calls           [][]string
	err             error
}

func (self *recordingRunner) Run(executable string, args ...string) error {
	call := append([]string{executable}, args...)
	for index, arg := range call {
		if path, isBodyFile := strings.CutPrefix(arg, "--body-file="); isBodyFile {
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			self.bodyFileContent = string(content)
			self.bodyFilePath = path
			call[index] = "--body-file=<temp>"
		}
	}
	self.calls = append(self.calls, call)
	return self.err
}

func (self *recordingRunner) RunWithEnv(_ []string, executable string, args ...string) error {
	return self.Run(executable, args...)
}
