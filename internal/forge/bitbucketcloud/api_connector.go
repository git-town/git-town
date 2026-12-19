package bitbucketcloud

import (
	"errors"
	"fmt"

	"github.com/git-town/git-town/v24/internal/cli/print"
	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/messages"
	"github.com/git-town/git-town/v24/pkg/colors"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/ktrysmt/go-bitbucket"
)

// type checks
var (
	apiConnector APIConnector
	_            forgedomain.Connector = apiConnector
)

// APIConnector provides access to the Bitbucket Cloud API.
type APIConnector struct {
	WebConnector
	client Mutable[bitbucket.Client]
	log    print.Logger
}

func (self APIConnector) FindProposal(branch, target gitdomain.LocalBranchName) (Option[forgedomain.Proposal], error) {
	self.log.Start(messages.APIProposalFindStart, branch, target)
	query := fmt.Sprintf("source.branch.name = %q AND destination.branch.name = %q", branch, target)
	result1, err := self.client.Value.Repositories.PullRequests.List(&bitbucket.PullRequestsOptions{
		Owner:    self.Organization,
		Query:    query,
		RepoSlug: self.Repository,
		States:   []string{"open", "new"},
	})
	if err != nil {
		self.log.Failed(err.Error())
		return None[forgedomain.Proposal](), err
	}
	if result1 == nil {
		self.log.Success("none")
		return None[forgedomain.Proposal](), nil
	}
	result2, ok := result1.(map[string]any)
	if !ok {
		self.log.Failed(messages.APIUnexpectedResultDataStructure)
		return None[forgedomain.Proposal](), nil
	}
	proposals1, has := result2["values"]
	if !has {
		self.log.Failed(messages.APIUnexpectedResultDataStructure)
		return None[forgedomain.Proposal](), nil
	}
	proposals2, ok := proposals1.([]any)
	if !ok {
		self.log.Failed(messages.APIUnexpectedResultDataStructure)
		return None[forgedomain.Proposal](), nil
	}
	result := []forgedomain.Proposal{}
	for _, proposal1 := range proposals2 {
		proposal2, ok := proposal1.(map[string]any)
		if !ok {
			self.log.Failed(messages.APIUnexpectedResultDataStructure)
			return None[forgedomain.Proposal](), nil
		}
		proposal3, err := parsePullRequest(proposal2)
		if err != nil {
			self.log.Failed(err.Error())
			return None[forgedomain.Proposal](), nil
		}
		if !proposal3.Active {
			continue
		}
		self.log.Success(fmt.Sprintf("#%d ", proposal3.Number))
		proposal := forgedomain.Proposal{Data: proposal3, ForgeType: forgedomain.ForgeTypeBitbucket}
		result = append(result, proposal)
	}
	switch len(result) {
	case 0:
		self.log.Success("none")
		return None[forgedomain.Proposal](), nil
	case 1:
		return Some(result[0]), nil
	default:
		return None[forgedomain.Proposal](), fmt.Errorf(messages.ProposalMultipleFromToFound, len(result), branch, target)
	}
}

func (self APIConnector) SearchProposals(branch gitdomain.LocalBranchName) ([]forgedomain.Proposal, error) {
	self.log.Start(messages.APIProposalSearchStart, branch.String())
	response1, err := self.client.Value.Repositories.PullRequests.List(&bitbucket.PullRequestsOptions{
		Owner:    self.Organization,
		Query:    fmt.Sprintf("source.branch.name = %q", branch),
		RepoSlug: self.Repository,
		States:   []string{"open", "new"},
	})
	if err != nil {
		self.log.Failed(err.Error())
		return []forgedomain.Proposal{}, err
	}
	response2, ok := response1.(map[string]any)
	if !ok {
		self.log.Failed(messages.APIUnexpectedResultDataStructure)
		return []forgedomain.Proposal{}, nil
	}
	proposals1, has := response2["values"]
	if !has {
		self.log.Failed(messages.APIUnexpectedResultDataStructure)
		return []forgedomain.Proposal{}, nil
	}
	proposals2, ok := proposals1.([]any)
	if !ok {
		self.log.Failed(messages.APIUnexpectedResultDataStructure)
		return []forgedomain.Proposal{}, nil
	}
	result := []forgedomain.Proposal{}
	for _, proposal1 := range proposals2 {
		proposal2, ok := proposal1.(map[string]any)
		if !ok {
			self.log.Failed(messages.APIUnexpectedResultDataStructure)
			return []forgedomain.Proposal{}, nil
		}
		proposal3, err := parsePullRequest(proposal2)
		if err != nil {
			self.log.Failed(err.Error())
			return []forgedomain.Proposal{}, nil
		}
		if !proposal3.Active {
			continue
		}
		self.log.Success(fmt.Sprintf("#%d ", proposal3.Number))
		proposal := forgedomain.Proposal{Data: proposal3, ForgeType: forgedomain.ForgeTypeBitbucket}
		result = append(result, proposal)
	}
	if len(result) == 0 {
		self.log.Success("none")
	}
	return result, nil
}

func (self APIConnector) SquashMergeProposal(number forgedomain.ProposalNumber, message Option[gitdomain.CommitMessage]) error {
	if number <= 0 {
		return errors.New(messages.ProposalNoNumberGiven)
	}
	self.log.Start(messages.ForgeBitbucketMergingViaAPI, colors.BoldGreen().Styled("#"+number.String()))
	options := &bitbucket.PullRequestsOptions{
		ID:       number.String(),
		Owner:    self.Organization,
		RepoSlug: self.Repository,
		Message:  message.GetOrZero().String(),
	}
	_, err := self.client.Value.Repositories.PullRequests.Merge(options)
	self.log.Finished(err)
	return err
}

func (self APIConnector) UpdateProposalBody(proposalData forgedomain.ProposalInterface, newBody forgedomain.ProposalBody) error {
	data := proposalData.(forgedomain.BitbucketCloudProposalData)
	self.log.Start(messages.APIProposalUpdateBody, colors.BoldGreen().Styled("#"+data.Number.String()))
	_, err := self.client.Value.Repositories.PullRequests.Update(&bitbucket.PullRequestsOptions{
		ID:                data.Number.String(),
		Owner:             self.Organization,
		RepoSlug:          self.Repository,
		SourceBranch:      data.Source.String(),
		DestinationBranch: data.Target.String(),
		Title:             data.Title.String(),
		Description:       newBody.String(),
		Draft:             data.Draft,
		CloseSourceBranch: data.CloseSourceBranch,
		Reviewers:         data.Reviewers,
	})
	self.log.Finished(err)
	return err
}

func (self APIConnector) UpdateProposalSource(proposalData forgedomain.ProposalInterface, source gitdomain.LocalBranchName) error {
	data := proposalData.(forgedomain.BitbucketCloudProposalData)
	self.log.Start(messages.APIUpdateProposalSource, colors.BoldGreen().Styled("#"+data.Number.String()), colors.BoldCyan().Styled(source.String()))
	_, err := self.client.Value.Repositories.PullRequests.Update(&bitbucket.PullRequestsOptions{
		ID:                data.Number.String(),
		Owner:             self.Organization,
		RepoSlug:          self.Repository,
		SourceBranch:      source.String(),
		DestinationBranch: data.Target.String(),
		Title:             data.Title.String(),
		Description:       data.Body.GetOrZero().String(),
		Draft:             data.Draft,
		CloseSourceBranch: data.CloseSourceBranch,
		Reviewers:         data.Reviewers,
	})
	self.log.Finished(err)
	return err
}

func (self APIConnector) UpdateProposalTarget(proposalData forgedomain.ProposalInterface, target gitdomain.LocalBranchName) error {
	data := proposalData.(forgedomain.BitbucketCloudProposalData)
	self.log.Start(messages.APIUpdateProposalTarget, colors.BoldGreen().Styled("#"+data.Number.String()), colors.BoldCyan().Styled(target.String()))
	_, err := self.client.Value.Repositories.PullRequests.Update(&bitbucket.PullRequestsOptions{
		ID:                data.Number.String(),
		Owner:             self.Organization,
		RepoSlug:          self.Repository,
		SourceBranch:      data.Source.String(),
		DestinationBranch: target.String(),
		Title:             data.Title.String(),
		Description:       data.Body.GetOrZero().String(),
		Draft:             data.Draft,
		CloseSourceBranch: data.CloseSourceBranch,
		Reviewers:         data.Reviewers,
	})
	self.log.Finished(err)
	return err
}

func (self APIConnector) VerifyCredentials() forgedomain.VerifyCredentialsResult {
	user, err := self.client.Value.User.Profile()
	if err != nil {
		return forgedomain.VerifyCredentialsResult{
			AuthenticatedUser:   None[string](),
			AuthenticationError: err,
			AuthorizationError:  nil,
		}
	}
	_, err = self.client.Value.Repositories.PullRequests.List(&bitbucket.PullRequestsOptions{
		Owner:    self.Organization,
		Query:    "",
		RepoSlug: self.Repository,
		States:   []string{},
	})
	return forgedomain.VerifyCredentialsResult{
		AuthenticatedUser:   NewOption(user.Username),
		AuthenticationError: nil,
		AuthorizationError:  err,
	}
}

// ============================================================================
// find proposals
// ============================================================================

var _ forgedomain.ProposalFinder = apiConnector // type check

// ============================================================================
// search proposals
// ============================================================================

var _ forgedomain.ProposalSearcher = apiConnector // type check

// ============================================================================
// squash-merge proposals
// ============================================================================

var _ forgedomain.ProposalMerger = apiConnector // type check

// ============================================================================
// update proposal body
// ============================================================================

var _ forgedomain.ProposalBodyUpdater = apiConnector // type check

// ============================================================================
// udpate proposal source
// ============================================================================

var _ forgedomain.ProposalSourceUpdater = apiConnector // type check

// ============================================================================
// update proposal target
// ============================================================================

var _ forgedomain.ProposalTargetUpdater = apiConnector // type check

// ============================================================================
// verify credentials
// ============================================================================

var _ forgedomain.CredentialVerifier = apiConnector // type check
