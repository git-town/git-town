package opcodes

import (
	"github.com/git-town/git-town/v24/internal/cli/clidomain"
	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/config/gitconfig"
	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/git/giturl"
	"github.com/git-town/git-town/v24/internal/messages"
	"github.com/git-town/git-town/v24/internal/vm/shared"
	. "github.com/git-town/git-town/v24/pkg/prelude"
)

// ProposalCreate creates a new proposal for the current branch.
type ProposalCreate struct {
	Branch        gitdomain.LocalBranchName
	Draft         forgedomain.ProposalDraft
	Interactive   clidomain.Interactive
	MainBranch    gitdomain.LocalBranchName
	ProposalBody  Option[forgedomain.ProposalBody]
	ProposalTitle Option[forgedomain.ProposalTitle]
}

func (self *ProposalCreate) Run(args shared.RunArgs) error {
	parentBranch, hasParentBranch := args.Config.Value.NormalConfig.Lineage.Parent(self.Branch).Get()
	if !hasParentBranch {
		args.FinalMessages.Addf(messages.ProposalNoParent, self.Branch)
		return nil
	}
	connector, hasConnector := args.Connector.Get()
	if !hasConnector {
		return forgedomain.UnsupportedServiceError()
	}
	if proposalFinder, canFindProposals := connector.(forgedomain.ProposalFinder); canFindProposals {
		existingProposalOpt, err := proposalFinder.FindProposal(self.Branch, parentBranch)
		if err != nil {
			args.FinalMessages.Addf(messages.ProposalFindProblem, err.Error())
			goto createProposal
		}
		if existingProposal, hasExistingProposal := existingProposalOpt.Get(); hasExistingProposal {
			if args.Config.Value.NormalConfig.BrowserEnabled {
				args.PrependOpcodes(
					&BrowserOpen{
						URL: existingProposal.Data.Data().URL,
					},
				)
			} else {
				args.FinalMessages.Addf(messages.BrowserOpen, existingProposal.Data.Data().URL)
			}
			return nil
		}
	}

createProposal:
	upstreamURL := None[giturl.Parts]()
	remotes, err := args.Git.Remotes(args.Backend)
	if err != nil {
		return err
	}
	if remotes.HasUpstream() {
		if upstream, hasUpstream := gitconfig.RemoteURL(args.Backend, gitdomain.RemoteUpstream).Get(); hasUpstream {
			upstreamURL = giturl.Parse(upstream)
		}
	}
	if upstream, hasUpstream := upstreamURL.Get(); hasUpstream {
		config := args.Config.Value.NormalConfig
		if hostnameOverride, hasHostnameOverride := config.HostingOriginHostname.Get(); hasHostnameOverride {
			// Only a shared alias inherits the development remote's hostname override.
			config.HostingOriginHostname = None[configdomain.HostingOriginHostname]()
			if development, hasDevelopment := config.DevURL(args.Backend).Get(); hasDevelopment && development.Host == upstream.Host {
				upstream.Host = hostnameOverride.String()
				upstreamURL = Some(upstream)
			}
		}
	}
	// TODO: create proposal with embedded lineage here. The lineage is loaded below.
	err = connector.CreateProposal(forgedomain.CreateProposalArgs{
		Branch:         self.Branch,
		Draft:          self.Draft,
		FrontendRunner: args.Frontend,
		Interactive:    self.Interactive,
		MainBranch:     self.MainBranch,
		ParentBranch:   parentBranch,
		ProposalBody:   self.ProposalBody,
		ProposalTitle:  self.ProposalTitle,
		UpstreamURL:    upstreamURL,
	})
	if err != nil {
		return err
	}

	if args.Config.Value.NormalConfig.ProposalBreadcrumb.Enabled() {
		// TODO: remove this once we embed the lineage when creating the proposal
		args.PrependOpcodes(&ProposalUpdateBreadcrumb{
			Branch: self.Branch,
		})
	}
	return nil
}
