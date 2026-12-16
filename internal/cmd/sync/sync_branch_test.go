package sync_test

import (
	"testing"

	"github.com/git-town/git-town/v24/internal/cmd/sync"
	"github.com/git-town/git-town/v24/internal/config"
	"github.com/git-town/git-town/v24/internal/config/configdomain"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/shoenig/test/must"
)

func TestFeatureSyncStrategy(t *testing.T) {
	t.Parallel()
	normalConfig := config.DefaultNormalConfig()
	normalConfig.SyncFeatureStrategy = configdomain.SyncFeatureStrategyCompress
	normalConfig.SyncPrototypeStrategy = configdomain.SyncPrototypeStrategyMerge

	t.Run("branch types that don't use a feature sync strategy", func(t *testing.T) {
		t.Parallel()
		for _, branchType := range []configdomain.BranchType{
			configdomain.BranchTypeContributionBranch,
			configdomain.BranchTypeMainBranch,
			configdomain.BranchTypeObservedBranch,
			configdomain.BranchTypePerennialBranch,
		} {
			have := sync.FeatureSyncStrategy(branchType, normalConfig)
			must.Eq(t, None[configdomain.SyncStrategy](), have)
		}
	})

	t.Run("feature branch", func(t *testing.T) {
		t.Parallel()
		have := sync.FeatureSyncStrategy(configdomain.BranchTypeFeatureBranch, normalConfig)
		must.True(t, have.EqualSome(configdomain.SyncStrategyCompress))
	})

	t.Run("parked branch", func(t *testing.T) {
		t.Parallel()
		have := sync.FeatureSyncStrategy(configdomain.BranchTypeParkedBranch, normalConfig)
		must.True(t, have.EqualSome(configdomain.SyncStrategyCompress))
	})

	t.Run("prototype branch", func(t *testing.T) {
		t.Parallel()
		have := sync.FeatureSyncStrategy(configdomain.BranchTypePrototypeBranch, normalConfig)
		must.True(t, have.EqualSome(configdomain.SyncStrategyMerge))
	})
}
