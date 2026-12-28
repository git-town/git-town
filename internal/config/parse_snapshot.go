package config

import (
	"cmp"
	"fmt"
	"os"

	"github.com/git-town/git-town/v24/internal/browser/browserdomain"
	"github.com/git-town/git-town/v24/internal/cli/clidomain"
	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/config/gitconfig"
	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/gohacks"
	"github.com/git-town/git-town/v24/internal/gohacks/stringss"
	"github.com/git-town/git-town/v24/internal/messages"
	"github.com/git-town/git-town/v24/internal/subshell/subshelldomain"
	"github.com/git-town/git-town/v24/pkg/colors"
	. "github.com/git-town/git-town/v24/pkg/prelude"
)

// NewBranchTypeOverridesInSnapshot provides the branch type overrides stored in the given Git metadata snapshot.
func NewBranchTypeOverridesInSnapshot(snapshot configdomain.SingleSnapshot, ignoreUnknown bool, runner subshelldomain.Runner) (configdomain.BranchTypeOverrides, error) {
	result := configdomain.BranchTypeOverrides{}
	for key, value := range snapshot { // okay to iterate the map in random order because we assign to a new map
		key, isBranchTypeKey := configdomain.ParseBranchTypeOverrideKey(key).Get()
		if !isBranchTypeKey {
			continue
		}
		branch := key.Branch()
		if branch == "" {
			// empty branch name --> delete it
			fmt.Fprintln(os.Stderr, colors.Cyan().Styled(messages.ConfigBranchTypeOverrideEmpty))
			_ = gitconfig.RemoveConfigValue(runner, configdomain.ConfigScopeLocal, key.Key)
			continue
		}
		trimmedValue := stringss.Trim(value)
		if trimmedValue.String() == "" {
			// empty branch type values are invalid --> delete it
			fmt.Fprintln(os.Stderr, colors.Cyan().Styled(messages.ConfigBranchTypeOverrideEmpty))
			_ = gitconfig.RemoveConfigValue(runner, configdomain.ConfigScopeLocal, key.Key)
			continue
		}
		branchTypeOpt, err := configdomain.ParseBranchType(trimmedValue, key.String())
		if err != nil {
			if ignoreUnknown {
				fmt.Fprintf(os.Stderr, "Ignoring unknown branch type override for %q: %s\n", branch, value)
			} else {
				return result, err
			}
		}
		if branchType, hasBranchType := branchTypeOpt.Get(); hasBranchType {
			result[branch] = branchType
		}
	}
	return result, nil
}

func NewLineageFromSnapshot(snapshot configdomain.SingleSnapshot, updateOutdated bool, runner subshelldomain.Runner) (configdomain.Lineage, error) {
	result := configdomain.NewLineage()
	for key, value := range snapshot.LineageEntries() { // okay to iterate the map in random order because we assign to a new map
		child := key.ChildBranch()
		if child == "" {
			// empty lineage entries are invalid --> delete it
			fmt.Fprintln(os.Stderr, colors.Cyan().Styled(messages.ConfigLineageEmptyChild))
			_ = gitconfig.RemoveConfigValue(runner, configdomain.ConfigScopeLocal, key.Key)
			continue
		}
		valueTrimmed := stringss.Trim(value)
		if valueTrimmed == "" {
			// empty lineage entries are invalid --> delete it
			fmt.Fprintln(os.Stderr, colors.Cyan().Styled(messages.ConfigLineageEmptyChild))
			_ = gitconfig.RemoveConfigValue(runner, configdomain.ConfigScopeLocal, key.Key)
			continue
		}
		if updateOutdated && child.String() == valueTrimmed.String() {
			fmt.Fprintln(os.Stderr, colors.Cyan().Styled(fmt.Sprintf(messages.ConfigLineageParentIsChild, child)))
			_ = gitconfig.RemoveConfigValue(runner, configdomain.ConfigScopeLocal, key.Key)
		}
		parent := gitdomain.LocalBranchNameOrPanic(valueTrimmed)
		result = result.Set(child, parent)
	}
	return result, nil
}

func NewPartialConfigFromSnapshot(snapshot configdomain.SingleSnapshot, updateOutdated bool, ignoreUnknown bool, runner subshelldomain.Runner) (configdomain.PartialConfig, error) {
	browserStr, hasBrowser := snapshot[configdomain.KeyBrowser]
	// keep-sorted start
	autoResolve, errAutoResolve := loadErr(snapshot, configdomain.KeyAutoResolve, gohacks.ParseBoolOpt[configdomain.AutoResolve], ignoreUnknown)
	autoSync, errAutoSync := loadErr(snapshot, configdomain.KeyAutoSync, gohacks.ParseBoolOpt[configdomain.AutoSync], ignoreUnknown)
	branchPrefix, errBranchPrefix := loadErr(snapshot, configdomain.KeyBranchPrefix, configdomain.ParseBranchPrefix, ignoreUnknown)
	branchTypeOverrides, errBranchTypeOverride := NewBranchTypeOverridesInSnapshot(snapshot, ignoreUnknown, runner)
	browserExecutable, browserEnabled, errBrowser := browserdomain.ParseBrowserOpt(NewOptionIfExists(browserStr, hasBrowser))
	compressStrategy, errCompressStrategy := loadErr(snapshot, configdomain.KeyCompressStrategy, configdomain.ParseCompressStrategy, ignoreUnknown)
	contributionRegex, errContributionRegex := loadErr(snapshot, configdomain.KeyContributionRegex, configdomain.ParseContributionRegex, ignoreUnknown)
	detached, errDetached := loadErr(snapshot, configdomain.KeyDetached, gohacks.ParseBoolOpt[configdomain.Detached], ignoreUnknown)
	displayTypes, errDisplayTypes := loadErr(snapshot, configdomain.KeyDisplayTypes, configdomain.ParseDisplayTypes, ignoreUnknown)
	featureRegex, errFeatureRegex := loadErr(snapshot, configdomain.KeyFeatureRegex, configdomain.ParseFeatureRegex, ignoreUnknown)
	forgeType, errForgeType := loadErr(snapshot, configdomain.KeyForgeType, forgedomain.ParseForgeType, ignoreUnknown)
	forgeURL, errForgeURL := loadErr(snapshot, configdomain.KeyForgeURL, configdomain.ParseForgeType, ignoreUnknown)
	githubConnectorType, errGithubConnectorType := loadErr(snapshot, configdomain.KeyGithubConnectorType, forgedomain.ParseGithubConnectorType, ignoreUnknown)
	gitlabConnectorType, errGitlabConnectorType := loadErr(snapshot, configdomain.KeyGitlabConnectorType, forgedomain.ParseGitlabConnectorType, ignoreUnknown)
	ignoreUncommitted, errIgnoreUncommitted := loadErr(snapshot, configdomain.KeyIgnoreUncommitted, gohacks.ParseBoolOpt[configdomain.IgnoreUncommitted], ignoreUnknown)
	interactive, errInteractive := loadErr(snapshot, configdomain.KeyInteractive, clidomain.NewInteractiveFromSnapshot, ignoreUnknown)
	lineage, errLineage := NewLineageFromSnapshot(snapshot, updateOutdated, runner)
	newBranchType1, errNewBranchType := loadErr(snapshot, configdomain.KeyNewBranchType, configdomain.ParseBranchType, ignoreUnknown)
	newBranchType2 := configdomain.NewBranchTypeOpt(newBranchType1)
	observedRegex, errObservedRegex := loadErr(snapshot, configdomain.KeyObservedRegex, configdomain.ParseObservedRegex, ignoreUnknown)
	offline, errOffline := loadErr(snapshot, configdomain.KeyOffline, gohacks.ParseBoolOpt[configdomain.Offline], ignoreUnknown)
	order, errOrder := loadErr(snapshot, configdomain.KeyOrder, configdomain.ParseOrder, ignoreUnknown)
	perennialRegex, errPerennialRegex := loadErr(snapshot, configdomain.KeyPerennialRegex, configdomain.ParsePerennialRegex, ignoreUnknown)
	proposalBreadcrumb, errProposalBreadcrumb := loadErr(snapshot, configdomain.KeyProposalBreadcrumb, configdomain.ParseProposalBreadcrumb, ignoreUnknown)
	proposalBreadcrumbDirection, errProposalBreadcrumbDirection := loadErr(snapshot, configdomain.KeyProposalBreadcrumbDirection, configdomain.ParseProposalBreadcrumbDirection, ignoreUnknown)
	pushBranches, errPushBranches := loadErr(snapshot, configdomain.KeyPushBranches, gohacks.ParseBoolOpt[configdomain.PushBranches], ignoreUnknown)
	pushHook, errPushHook := loadErr(snapshot, configdomain.KeyPushHook, gohacks.ParseBoolOpt[configdomain.PushHook], ignoreUnknown)
	shareNewBranches, errShareNewBranches := loadErr(snapshot, configdomain.KeyShareNewBranches, configdomain.ParseShareNewBranches, ignoreUnknown)
	shipDeleteTrackingBranch, errShipDeleteTrackingBranch := loadErr(snapshot, configdomain.KeyShipDeleteTrackingBranch, gohacks.ParseBoolOpt[configdomain.ShipDeleteTrackingBranch], ignoreUnknown)
	shipEnterMessage, errShipEnterMessage := loadErr(snapshot, configdomain.KeyShipEnterMessage, gohacks.ParseBoolOpt[configdomain.ShipEnterMessage], ignoreUnknown)
	shipStrategy, errShipStrategy := loadErr(snapshot, configdomain.KeyShipStrategy, configdomain.ParseShipStrategy, ignoreUnknown)
	stash, errStash := loadErr(snapshot, configdomain.KeyStash, gohacks.ParseBoolOpt[configdomain.Stash], ignoreUnknown)
	syncFeatureStrategy, errSyncFeatureStrategy := loadErr(snapshot, configdomain.KeySyncFeatureStrategy, configdomain.ParseSyncFeatureStrategy, ignoreUnknown)
	syncPerennialStrategy, errSyncPerennialStrategy := loadErr(snapshot, configdomain.KeySyncPerennialStrategy, configdomain.ParseSyncPerennialStrategy, ignoreUnknown)
	syncPrototypeStrategy, errSyncPrototypeStrategy := loadErr(snapshot, configdomain.KeySyncPrototypeStrategy, configdomain.ParseSyncPrototypeStrategy, ignoreUnknown)
	syncTags, errSyncTags := loadErr(snapshot, configdomain.KeySyncTags, gohacks.ParseBoolOpt[configdomain.SyncTags], ignoreUnknown)
	syncUpstream, errSyncUpstream := loadErr(snapshot, configdomain.KeySyncUpstream, gohacks.ParseBoolOpt[configdomain.SyncUpstream], ignoreUnknown)
	unknownBranchType1, errUnknownBranchType := loadErr(snapshot, configdomain.KeyUnknownBranchType, configdomain.ParseBranchType, ignoreUnknown)
	unknownBranchType2 := configdomain.UnknownBranchTypeOpt(unknownBranchType1)
	// keep-sorted end
	err := cmp.Or(
		errAutoResolve,
		errAutoSync,
		errBranchPrefix,
		errBranchTypeOverride,
		errBrowser,
		errCompressStrategy,
		errContributionRegex,
		errDetached,
		errDisplayTypes,
		errFeatureRegex,
		errForgeType,
		errForgeURL,
		errGithubConnectorType,
		errGitlabConnectorType,
		errIgnoreUncommitted,
		errInteractive,
		errLineage,
		errNewBranchType,
		errObservedRegex,
		errOffline,
		errOrder,
		errPerennialRegex,
		errProposalBreadcrumb,
		errProposalBreadcrumbDirection,
		errPushBranches,
		errPushHook,
		errShareNewBranches,
		errShipDeleteTrackingBranch,
		errShipEnterMessage,
		errShipStrategy,
		errStash,
		errSyncFeatureStrategy,
		errSyncPerennialStrategy,
		errSyncPrototypeStrategy,
		errSyncTags,
		errSyncUpstream,
		errUnknownBranchType,
	)
	return configdomain.PartialConfig{
		Aliases:                     snapshot.Aliases(),
		AutoResolve:                 autoResolve,
		AutoSync:                    autoSync,
		BitbucketAPIToken:           load(snapshot, configdomain.KeyBitbucketAPIToken, forgedomain.ParseBitbucketAPIToken),
		BitbucketUsername:           load(snapshot, configdomain.KeyBitbucketUsername, forgedomain.ParseBitbucketUsername),
		BranchPrefix:                branchPrefix,
		BranchTypeOverrides:         branchTypeOverrides,
		BrowserExecutable:           browserExecutable,
		BrowserEnabled:              browserEnabled,
		CompressStrategy:            compressStrategy,
		ForgejoToken:                load(snapshot, configdomain.KeyForgejoToken, forgedomain.ParseForgejoToken),
		ContributionRegex:           contributionRegex,
		Detached:                    detached,
		DevRemote:                   load(snapshot, configdomain.KeyDevRemote, gitdomain.NewRemote),
		DisplayTypes:                displayTypes,
		DryRun:                      None[configdomain.DryRun](),
		FeatureRegex:                featureRegex,
		ForgeType:                   forgeType,
		GithubConnectorType:         githubConnectorType,
		GithubToken:                 load(snapshot, configdomain.KeyGithubToken, forgedomain.ParseGithubToken),
		GitlabConnectorType:         gitlabConnectorType,
		GitlabToken:                 load(snapshot, configdomain.KeyGitlabToken, forgedomain.ParseGitlabToken),
		GitUserEmail:                load(snapshot, configdomain.KeyGitUserEmail, gitdomain.ParseGitUserEmail),
		GitUserName:                 load(snapshot, configdomain.KeyGitUserName, gitdomain.GitUserNameOptFromString),
		GiteaToken:                  load(snapshot, configdomain.KeyGiteaToken, forgedomain.ParseGiteaToken),
		HostingOriginHostname:       load(snapshot, configdomain.KeyHostingOriginHostname, configdomain.ParseHostingOriginHostname),
		IgnoreUncommitted:           ignoreUncommitted,
		Interactive:                 interactive,
		Lineage:                     lineage,
		MainBranch:                  load(snapshot, configdomain.KeyMainBranch, gitdomain.LocalBranchNameOpt),
		NewBranchType:               newBranchType2,
		ObservedRegex:               observedRegex,
		Order:                       order,
		Offline:                     offline,
		PerennialBranches:           load(snapshot, configdomain.KeyPerennialBranches, gitdomain.ParseLocalBranchNames),
		PerennialRegex:              perennialRegex,
		ProposalBreadcrumb:          proposalBreadcrumb,
		ProposalBreadcrumbDirection: proposalBreadcrumbDirection,
		PushBranches:                pushBranches,
		PushHook:                    pushHook,
		ForgeURL:                    forgeURL,
		ShareNewBranches:            shareNewBranches,
		ShipDeleteTrackingBranch:    shipDeleteTrackingBranch,
		ShipEnterMessage:            shipEnterMessage,
		ShipStrategy:                shipStrategy,
		Stash:                       stash,
		SyncFeatureStrategy:         syncFeatureStrategy,
		SyncPerennialStrategy:       syncPerennialStrategy,
		SyncPrototypeStrategy:       syncPrototypeStrategy,
		SyncTags:                    syncTags,
		SyncUpstream:                syncUpstream,
		UnknownBranchType:           unknownBranchType2,
		Verbose:                     None[configdomain.Verbose](),
	}, err
}

func load[T any](snapshot configdomain.SingleSnapshot, key configdomain.Key, parseFunc func(stringss.Trimmed) T) T { //nolint:ireturn
	if value, has := snapshot[key]; has {
		return parseFunc(stringss.Trim(value))
	}
	var zero T
	return zero
}

func loadErr[T any](snapshot configdomain.SingleSnapshot, key configdomain.Key, parseFunc func(stringss.Trimmed, string) (T, error), ignoreUnknown bool) (T, error) { //nolint:ireturn
	valueStr, has := snapshot[key]
	if !has {
		var zero T
		return zero, nil
	}
	value, err := parseFunc(stringss.Trim(valueStr), key.String())
	if err != nil {
		var zero T
		if ignoreUnknown {
			fmt.Fprintf(os.Stderr, "Ignoring invalid value for %q: %q\n", key, valueStr)
			return zero, nil
		}
		return zero, err
	}
	return value, nil
}
