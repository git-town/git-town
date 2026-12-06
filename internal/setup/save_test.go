package setup_test

import (
	"testing"

	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/setup"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/shoenig/test/must"
)

func TestAdvancedSetupSettings(t *testing.T) {
	t.Parallel()

	t.Run("copies only advanced setup settings", func(t *testing.T) {
		t.Parallel()
		give := configdomain.EmptyPartialConfig()
		give.AutoSync = Some(configdomain.AutoSync(false))
		give.DevRemote = Some(gitdomain.RemoteOrigin)
		give.PerennialBranches = gitdomain.NewLocalBranchNames("qa")
		give.ShipEnterMessage = Some(configdomain.ShipEnterMessage(false))
		give.ShipStrategy = Some(configdomain.ShipStrategySquashMerge)
		have := setup.AdvancedSetupSettings(give)
		must.True(t, have.AutoSync.EqualSome(configdomain.AutoSync(false)))
		must.True(t, have.ShipStrategy.EqualSome(configdomain.ShipStrategySquashMerge))
		must.Eq(t, None[gitdomain.Remote](), have.DevRemote)
		must.Eq(t, 0, len(have.PerennialBranches))
		must.Eq(t, None[configdomain.ShipEnterMessage](), have.ShipEnterMessage)
	})
}
