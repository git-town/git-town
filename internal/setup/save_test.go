package setup_test

import (
	"os"
	"testing"

	"github.com/git-town/git-town/v24/internal/cli/dialog"
	"github.com/git-town/git-town/v24/internal/config"
	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/config/configfile"
	"github.com/git-town/git-town/v24/internal/config/gitconfig"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/setup"
	"github.com/git-town/git-town/v24/internal/test/testruntime"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/shoenig/test/must"
)

func TestAdvancedSetupSettings(t *testing.T) {
	t.Parallel()

	t.Run("copies only advanced setup settings", func(t *testing.T) {
		t.Parallel()
		give := configdomain.EmptyPartialConfig()
		give.AutoSync = Some(configdomain.AutoSync(false))
		give.CompressStrategy = Some(configdomain.CompressStrategySquash)
		give.DevRemote = Some(gitdomain.RemoteOrigin)
		give.PerennialBranches = gitdomain.NewLocalBranchNames("qa")
		give.ShipEnterMessage = Some(configdomain.ShipEnterMessage(false))
		give.ShipStrategy = Some(configdomain.ShipStrategySquashMerge)
		have := setup.AdvancedSetupSettings(give)
		must.True(t, have.AutoSync.EqualSome(configdomain.AutoSync(false)))
		must.True(t, have.CompressStrategy.EqualSome(configdomain.CompressStrategySquash))
		must.True(t, have.ShipStrategy.EqualSome(configdomain.ShipStrategySquashMerge))
		must.Eq(t, None[gitdomain.Remote](), have.DevRemote)
		must.Eq(t, 0, len(have.PerennialBranches))
		must.Eq(t, None[configdomain.ShipEnterMessage](), have.ShipEnterMessage)
	})
}

func TestSave(t *testing.T) {
	t.Parallel()

	t.Run("keeps the local Git settings if it cannot save the config file", func(t *testing.T) {
		t.Parallel()
		repo := testruntime.CreateGitTown(t)
		must.NoError(t, gitconfig.SetAutoSync(repo.TestRunner, false, configdomain.ConfigScopeLocal))
		must.NoError(t, gitconfig.SetBranchPrefix(repo.TestRunner, "acme-", configdomain.ConfigScopeLocal))
		before := repo.Config.Reload(repo.TestRunner).Local
		must.EqOp(t, "false", before[configdomain.KeyAutoSync])
		gitLocal, err := config.NewPartialConfigFromSnapshot(before, false, false, nil)
		must.NoError(t, err)
		repo.Config.GitLocal = gitLocal
		// a folder with the name of the config file prevents saving the config file
		must.NoError(t, os.Mkdir(configfile.FileName, 0o700))
		defer os.Remove(configfile.FileName)
		userInput := setup.UserInput{
			StorageLocation: dialog.ConfigStorageOptionFile,
			ValidatedConfig: configdomain.ValidatedConfigData{MainBranch: "main"},
		}
		err = setup.Save(userInput, repo.Config, setup.Data{}, false, repo.TestRunner)
		must.ErrorContains(t, err, configfile.FileName)
		must.Eq(t, before, repo.Config.Reload(repo.TestRunner).Local)
	})
}
