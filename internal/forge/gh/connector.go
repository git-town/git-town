package gh

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/git-town/git-town/v24/internal/browser/browserdomain"
	"github.com/git-town/git-town/v24/internal/cli/print"
	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	"github.com/git-town/git-town/v24/internal/forge/github"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/gohacks/stringslice"
	"github.com/git-town/git-town/v24/internal/messages"
	"github.com/git-town/git-town/v24/internal/subshell/subshelldomain"
	"github.com/git-town/git-town/v24/pkg/colors"
	. "github.com/git-town/git-town/v24/pkg/prelude"
)

// type checks
var (
	ghConnector Connector
	_           forgedomain.Connector = ghConnector
)

// Connector talks to the GitHub API through the "gh" executable.
type Connector struct {
	Backend        subshelldomain.Querier
	BrowserEnabled browserdomain.BrowserEnabled
	FinalMessages  stringslice.Collector
	Frontend       subshelldomain.Runner
	Log            print.Logger
}

func (self Connector) BrowseRepository(runner subshelldomain.Runner) error {
	return runner.Run("gh", "browse")
}

func (self Connector) CreateProposal(data forgedomain.CreateProposalArgs) error {
	args := []string{"pr", "create", "--head=" + data.Branch.String(), "--base=" + data.ParentBranch.String()}
	if data.Draft.ShouldCreateDraftProposals() {
		args = append(args, "--draft")
	}
	title, hasTitle := data.ProposalTitle.Get()
	body, hasBody := data.ProposalBody.Get()
	if hasTitle {
		args = append(args, "--title="+title.String())
	}
	if hasBody {
		if data.Interactive.IsEnabled() {
			var bodyFilePath string
			var err error
			bodyFilePath, err = createProposalFile(body)
			if err == nil {
				defer func() {
					_ = os.Remove(bodyFilePath)
				}()
				args = append(args, "--body-file="+bodyFilePath, "--editor")
				goto InteractiveSetupDone
			}
			self.FinalMessages.Addf(messages.ProposeCannotCreateTempFile, err.Error())
		}
		args = append(args, "--body="+body.String())
	}
InteractiveSetupDone:
	infoMissing := !hasTitle || !hasBody
	if infoMissing && data.Interactive.IsDisabled() {
		args = append(args, "--fill")
	}
	if err := self.Frontend.Run("gh", args...); err != nil {
		return err
	}
	proposal, err := self.FindProposal(data.Branch, data.ParentBranch)
	if err != nil || proposal.IsNone() {
		return err
	}
	args = []string{"pr", "view"}
	if self.BrowserEnabled {
		args = append(args, "--web")
	}
	return self.Frontend.Run("gh", args...)
}

func (self Connector) DefaultProposalMessage(data forgedomain.ProposalData) string {
	return github.DefaultProposalMessage(data)
}

func (self Connector) FindProposal(branch, target gitdomain.LocalBranchName) (Option[forgedomain.Proposal], error) {
	self.Log.Start(messages.APIProposalFindStart, branch, target)
	out, err := self.Backend.Query("gh", "pr", "list", "--head="+branch.String(), "--base="+target.String(), "--json=number,title,body,mergeable,headRefName,baseRefName,url")
	if err != nil {
		self.Log.Failed(err.Error())
		return None[forgedomain.Proposal](), err
	}
	proposals, err := ParseJSONOutput(out)
	if err != nil {
		self.Log.Failed(err.Error())
		return None[forgedomain.Proposal](), err
	}
	switch len(proposals) {
	case 0:
		self.Log.Success("none")
		return None[forgedomain.Proposal](), nil
	case 1:
		proposal := proposals[0]
		self.Log.Log(fmt.Sprintf("%s (%s)", colors.BoldGreen().Styled("#"+proposal.Data.Data().Number.String()), proposal.Data.Data().Title))
		return Some(proposals[0]), nil
	default:
		self.Log.Success("multiple")
		return None[forgedomain.Proposal](), fmt.Errorf(messages.ProposalMultipleFromToFound, len(proposals), branch, target)
	}
}

func (self Connector) ProposalReference(data forgedomain.ProposalData) string {
	return github.ProposalReference(data)
}

func (self Connector) SearchProposals(branch gitdomain.LocalBranchName) ([]forgedomain.Proposal, error) {
	self.Log.Start(messages.APIProposalSearchStart, branch.String())
	out, err := self.Backend.Query("gh", "pr", "list", "--head="+branch.String(), "--json=number,title,body,mergeable,headRefName,baseRefName,url")
	if err != nil {
		self.Log.Failed(err.Error())
		return []forgedomain.Proposal{}, err
	}
	proposals, err := ParseJSONOutput(out)
	if err != nil {
		self.Log.Failed(err.Error())
		return []forgedomain.Proposal{}, err
	}
	ids := make([]string, len(proposals))
	for p, proposal := range proposals {
		ids[p] = colors.BoldGreen().Styled(fmt.Sprintf("#%d", proposal.Data.Data().Number))
	}
	if len(proposals) == 0 {
		self.Log.Success("none")
	} else {
		self.Log.Log(strings.Join(ids, ", "))
	}
	return proposals, err
}

func (self Connector) SquashMergeProposal(number forgedomain.ProposalNumber, message Option[gitdomain.CommitMessage]) error {
	args := []string{"pr", "merge", "--squash"}

	if commitMessage, hasCommitMessage := message.Get(); hasCommitMessage {
		messageParts := commitMessage.Parts()
		if messageParts.Title.String() != "" {
			args = append(args, "--subject="+messageParts.Title.String())
		}
		if messageParts.Body != "" {
			args = append(args, "--body="+messageParts.Body)
		}
	}

	args = append(args, number.String())
	return self.Frontend.Run("gh", args...)
}

func (self Connector) UpdateProposalBody(proposalData forgedomain.ProposalInterface, updatedBody forgedomain.ProposalBody) error {
	return self.Frontend.Run("gh", "pr", "edit", proposalData.Data().Number.String(), "--body="+updatedBody.String())
}

func (self Connector) UpdateProposalTarget(proposalData forgedomain.ProposalInterface, target gitdomain.LocalBranchName) error {
	return self.Frontend.Run("gh", "pr", "edit", proposalData.Data().Number.String(), "--base="+target.String())
}

func (self Connector) VerifyCredentials() forgedomain.VerifyCredentialsResult {
	output, err := self.Backend.Query("gh", "auth", "status", "--active")
	if err != nil {
		return forgedomain.VerifyCredentialsResult{
			AuthenticatedUser:   None[string](),
			AuthenticationError: err,
			AuthorizationError:  nil,
		}
	}
	return ParsePermissionsOutput(output)
}

// ============================================================================
// browse the repo
// ============================================================================

// ============================================================================
// create proposals
// ============================================================================

// ============================================================================
// find proposals
// ============================================================================

var _ forgedomain.ProposalFinder = ghConnector // type-check

// ============================================================================
// search proposals
// ============================================================================

var _ forgedomain.ProposalSearcher = ghConnector // type-check

// ============================================================================
// squash-merge proposals
// ============================================================================

var _ forgedomain.ProposalMerger = ghConnector // type-check

// ============================================================================
// update proposal body
// ============================================================================

var _ forgedomain.ProposalBodyUpdater = ghConnector // type-check

// ============================================================================
// update proposal target
// ============================================================================

var _ forgedomain.ProposalTargetUpdater = ghConnector // type-check

// ============================================================================
// verify credentials
// ============================================================================

var _ forgedomain.CredentialVerifier = ghConnector // type check

func ParsePermissionsOutput(output string) forgedomain.VerifyCredentialsResult {
	result := forgedomain.VerifyCredentialsResult{
		AuthenticatedUser:   None[string](),
		AuthenticationError: nil,
		AuthorizationError:  nil,
	}
	lines := stringslice.NonEmptyLines(output)
	parsePermissionsOnce.Do(func() {
		parsePermissionsLoggedInRegex = regexp.MustCompile(`Logged in to github.com account (\w+)`)
		parsePermissionsScopesRegex = regexp.MustCompile(`Token scopes: (.+)`)
	})
	for _, line := range lines {
		matches := parsePermissionsLoggedInRegex.FindStringSubmatch(line)
		if matches != nil {
			result.AuthenticatedUser = NewOption(matches[1])
			break
		}
	}
	if result.AuthenticatedUser.IsNone() {
		result.AuthenticationError = errors.New(messages.AuthenticationMissing)
	}
	for _, line := range lines {
		matches := parsePermissionsScopesRegex.FindStringSubmatch(line)
		if matches != nil {
			parts := strings.Split(matches[1], ", ")
			if slices.Contains(parts, "'repo'") {
				break
			}
			result.AuthorizationError = fmt.Errorf(messages.AuthorizationMissing, parts)
		}
	}
	return result
}

// createProposalFile creates the temporary file needed for creating a proposal interactively
func createProposalFile(body forgedomain.ProposalBody) (filename string, err error) { //nolint:nonamedreturns
	bodyFile, err := os.CreateTemp("", "git-town-proposal-body-*")
	if err != nil {
		return "", err
	}
	if _, err := bodyFile.WriteString(body.String()); err != nil {
		_ = bodyFile.Close()
		_ = os.Remove(bodyFile.Name())
		return "", err
	}
	if err := bodyFile.Close(); err != nil {
		_ = os.Remove(bodyFile.Name())
		return "", err
	}
	return bodyFile.Name(), nil
}

var (
	parsePermissionsOnce          sync.Once
	parsePermissionsLoggedInRegex *regexp.Regexp
	parsePermissionsScopesRegex   *regexp.Regexp
)
