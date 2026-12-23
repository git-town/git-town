package github

import (
	"fmt"
	"net/url"

	"github.com/git-town/git-town/v24/internal/browser"
	"github.com/git-town/git-town/v24/internal/browser/browserdomain"
	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	"github.com/git-town/git-town/v24/internal/git/giturl"
	"github.com/git-town/git-town/v24/internal/messages"
	"github.com/git-town/git-town/v24/internal/subshell/subshelldomain"
	. "github.com/git-town/git-town/v24/pkg/prelude"
)

var (
	webConnector WebConnector
	_            forgedomain.Connector = webConnector
)

// WebConnector provides connectivity to GitHub through the GitHub website.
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
	upstreamURL, err := data.UpstreamURL()
	if err != nil {
		return err
	}
	if data.Draft.ShouldCreateDraftProposals() {
		fmt.Println(messages.ProposalDraftUnsupported)
	}
	browser.Open(self.NewProposalURL(data, upstreamURL), data.FrontendRunner, self.browserExecutable, self.browserEnabled)
	return nil
}

func (self WebConnector) DefaultProposalMessage(data forgedomain.ProposalData) string {
	return DefaultProposalMessage(data)
}

func (self WebConnector) NewProposalURL(data forgedomain.CreateProposalArgs, upstreamURL Option[giturl.Parts]) string {
	repositoryURL := self.RepositoryURL()
	head := url.PathEscape(data.Branch.String())
	if upstream, hasUpstream := upstreamURL.Get(); hasUpstream && upstream.Host == self.Hostname && data.ParentBranch == data.MainBranch {
		// Stacked parents live on the fork; only main targets the upstream repository.
		repositoryURL = RepositoryURL(self.HostnameWithStandardPort(), url.PathEscape(upstream.Org), url.PathEscape(upstream.Repo))
		head = url.PathEscape(self.Organization) + ":" + url.PathEscape(self.Repository) + ":" + head
	}
	result := fmt.Sprintf("%s/compare/%s...%s?expand=1", repositoryURL, url.PathEscape(data.ParentBranch.String()), head)
	if title, hasTitle := data.ProposalTitle.Get(); hasTitle {
		result += "&title=" + url.QueryEscape(title.String())
	}
	if body, hasBody := data.ProposalBody.Get(); hasBody {
		result += "&body=" + url.QueryEscape(body.String())
	}
	return result
}

func (self WebConnector) ProposalReference(data forgedomain.ProposalData) string {
	return ProposalReference(data)
}

func (self WebConnector) RepositoryURL() string {
	return RepositoryURL(self.HostnameWithStandardPort(), self.Organization, self.Repository)
}

func DefaultProposalMessage(data forgedomain.ProposalData) string {
	return forgedomain.CommitBody(data, fmt.Sprintf("%s (#%d)", data.Title, data.Number))
}

func ProposalReference(data forgedomain.ProposalData) string {
	if data.Number.Int() > 0 {
		return "#" + data.Number.String()
	}
	return forgedomain.ProposalReferenceFallback(data)
}
