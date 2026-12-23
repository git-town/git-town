package gitea

import (
	"fmt"
	"net/url"

	"github.com/git-town/git-town/v24/internal/browser"
	"github.com/git-town/git-town/v24/internal/browser/browserdomain"
	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	"github.com/git-town/git-town/v24/internal/subshell/subshelldomain"
	. "github.com/git-town/git-town/v24/pkg/prelude"
)

var (
	webConnector WebConnector
	_            forgedomain.Connector = webConnector
)

// WebConnector provides connectivity to gitea through the browser.
type WebConnector struct {
	forgedomain.HostedRepoInfo
	browserEnabled    browserdomain.BrowserEnabled
	browserExecutable Option[browserdomain.BrowserExecutable]
}

func (self WebConnector) BrowseRepository(runner subshelldomain.Runner) error {
	browser.Open(self.RepositoryURL(), runner, self.browserExecutable, self.browserEnabled)
	return nil
}

func (self WebConnector) CreateProposal(data forgedomain.CreateProposalArgs) error {
	browser.Open(self.NewProposalURL(data), data.FrontendRunner, self.browserExecutable, self.browserEnabled)
	return nil
}

func (self WebConnector) DefaultProposalMessage(data forgedomain.ProposalData) string {
	return forgedomain.CommitBody(data, fmt.Sprintf("%s (#%d)", data.Title, data.Number))
}

func (self WebConnector) NewProposalURL(data forgedomain.CreateProposalArgs) string {
	toCompare := data.ParentBranch.String() + "..." + data.Branch.String()
	result := fmt.Sprintf("%s/compare/%s", self.RepositoryURL(), url.PathEscape(toCompare))
	if data.Draft.ShouldCreateDraftProposals() {
		query := url.Values{}
		proposalTitle := data.ProposalTitle.GetOr(forgedomain.ProposalTitle(data.Branch.String())).AddPrefix("WIP:")
		query.Add("title", proposalTitle.String())
		result += "?" + query.Encode()
	}
	return result
}

func (self WebConnector) ProposalReference(data forgedomain.ProposalData) string {
	return forgedomain.ProposalReferenceFallback(data)
}

func (self WebConnector) RepositoryURL() string {
	return fmt.Sprintf("https://%s/%s/%s", self.HostnameWithStandardPort(), self.Organization, self.Repository)
}
