package glab

import (
	"fmt"
	"strings"

	"github.com/git-town/git-town/v24/internal/browser/browserdomain"
	"github.com/git-town/git-town/v24/internal/cli/print"
	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	"github.com/git-town/git-town/v24/internal/forge/gitlab"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/messages"
	"github.com/git-town/git-town/v24/internal/subshell/subshelldomain"
	"github.com/git-town/git-town/v24/pkg/colors"
	. "github.com/git-town/git-town/v24/pkg/prelude"
)

// type checks
var (
	glabConnector Connector
	_             forgedomain.Connector = glabConnector
)

// Connector provides standardized connectivity for the given repository (github.com/owner/repo)
// via the GitHub API.
type Connector struct {
	Backend        subshelldomain.Querier
	BrowserEnabled browserdomain.BrowserEnabled
	Frontend       subshelldomain.Runner
	Log            print.Logger
}

func (self Connector) BrowseRepository(runner subshelldomain.Runner) error {
	return runner.Run("glab", "repo", "view", "--web")
}

func (self Connector) CreateProposal(data forgedomain.CreateProposalArgs) error {
	args := []string{"mr", "create", "--source-branch=" + data.Branch.String(), "--target-branch=" + data.ParentBranch.String()}
	if data.Draft.ShouldCreateDraftProposals() {
		args = append(args, "--draft")
	}
	title, hasTitle := data.ProposalTitle.Get()
	if hasTitle {
		args = append(args, "--title="+title.String())
	}
	body, hasBody := data.ProposalBody.Get()
	if hasBody {
		args = append(args, "--description="+body.String())
	}
	if !hasTitle || !hasBody {
		args = append(args, "--fill")
	}
	if self.BrowserEnabled {
		args = append(args, "--web")
	} else {
		args = append(args, "--yes")
	}
	return self.Frontend.Run("glab", args...)
}

func (self Connector) DefaultProposalMessage(data forgedomain.ProposalData) string {
	return gitlab.DefaultProposalMessage(data)
}

func (self Connector) FindProposal(branch, target gitdomain.LocalBranchName) (Option[forgedomain.Proposal], error) {
	self.Log.Start(messages.APIProposalFindStart, branch, target)
	out, err := self.Backend.Query("glab", "mr", "list", "--source-branch="+branch.String(), "--target-branch="+target.String(), "--output=json")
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
		return Some(proposal), nil
	default:
		self.Log.Success("multiple")
		return None[forgedomain.Proposal](), fmt.Errorf(messages.ProposalMultipleFromFound, len(proposals), branch)
	}
}

func (self Connector) ProposalReference(data forgedomain.ProposalData) string {
	return gitlab.ProposalReference(data)
}

func (self Connector) SearchProposals(branch gitdomain.LocalBranchName) ([]forgedomain.Proposal, error) {
	self.Log.Start(messages.APIProposalSearchStart, branch.String())
	out, err := self.Backend.Query("glab", "mr", "list", "--source-branch="+branch.String(), "--output=json")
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
	args := []string{"mr", "merge", "--squash"}
	if commitMessage, hasCommitMessage := message.Get(); hasCommitMessage {
		args = append(args, "--squash-message="+commitMessage.String())
	}
	args = append(args, number.String())
	return self.Frontend.Run("glab", args...)
}

func (self Connector) UpdateProposalBody(proposalData forgedomain.ProposalInterface, updatedDescription forgedomain.ProposalBody) error {
	return self.Frontend.Run("glab", "mr", "update", proposalData.Data().Number.String(), "--description="+updatedDescription.String())
}

func (self Connector) UpdateProposalTarget(proposalData forgedomain.ProposalInterface, target gitdomain.LocalBranchName) error {
	return self.Frontend.Run("glab", "mr", "update", proposalData.Data().Number.String(), "--target-branch="+target.String())
}

func (self Connector) VerifyCredentials() forgedomain.VerifyCredentialsResult {
	output, err := self.Backend.Query("glab", "auth", "status")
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

var _ forgedomain.ProposalFinder = glabConnector // type check

// ============================================================================
// search proposals
// ============================================================================

var _ forgedomain.ProposalSearcher = glabConnector // type check

// ============================================================================
// squash-merge proposals
// ============================================================================

var _ forgedomain.ProposalMerger = glabConnector // type check

// ============================================================================
// update proposal body
// ============================================================================

var _ forgedomain.ProposalBodyUpdater = glabConnector // type check

// ============================================================================
// update proposal target
// ============================================================================

var _ forgedomain.ProposalTargetUpdater = glabConnector // type check

// ============================================================================
// verify credentials
// ============================================================================

var _ forgedomain.CredentialVerifier = glabConnector
