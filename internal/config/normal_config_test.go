package config_test

import (
	"testing"

	"github.com/git-town/git-town/v24/internal/config"
	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/shoenig/test/must"
)

func TestNormalConfig(t *testing.T) {
	t.Parallel()

	t.Run("Author", func(t *testing.T) {
		t.Parallel()
		config := config.NormalConfig{
			GitUserEmail: Some(gitdomain.GitUserEmail("email")),
			GitUserName:  Some(gitdomain.GitUserName("name")),
		}
		have := config.Author().GetOrPanic()
		want := gitdomain.Author("name <email>")
		must.EqOp(t, want, have)
	})

	t.Run("FeatureSyncStrategy", func(t *testing.T) {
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
				have := normalConfig.FeatureSyncStrategy(branchType)
				must.Eq(t, None[configdomain.SyncStrategy](), have)
			}
		})

		t.Run("feature branch", func(t *testing.T) {
			t.Parallel()
			have := normalConfig.FeatureSyncStrategy(configdomain.BranchTypeFeatureBranch)
			must.True(t, have.EqualSome(configdomain.SyncStrategyCompress))
		})

		t.Run("parked branch", func(t *testing.T) {
			t.Parallel()
			have := normalConfig.FeatureSyncStrategy(configdomain.BranchTypeParkedBranch)
			must.True(t, have.EqualSome(configdomain.SyncStrategyCompress))
		})

		t.Run("prototype branch", func(t *testing.T) {
			t.Parallel()
			have := normalConfig.FeatureSyncStrategy(configdomain.BranchTypePrototypeBranch)
			must.True(t, have.EqualSome(configdomain.SyncStrategyMerge))
		})
	})
}
