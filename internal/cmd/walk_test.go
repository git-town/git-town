package cmd_test

import (
	"testing"

	"github.com/git-town/git-town/v24/internal/cmd"
	"github.com/git-town/git-town/v24/internal/config"
	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/shoenig/test/must"
)

func TestAmendableWalkBranches(t *testing.T) {
	t.Parallel()

	observedRegex, err := configdomain.ParseObservedRegex("^automation/", "test")
	must.NoError(t, err)
	validatedConfig := config.ValidatedConfig{
		NormalConfig: config.NormalConfig{
			BranchTypeOverrides: configdomain.BranchTypeOverrides{
				"contribution": configdomain.BranchTypeContributionBranch,
				"feature":      configdomain.BranchTypeFeatureBranch,
				"observed":     configdomain.BranchTypeObservedBranch,
				"parked":       configdomain.BranchTypeParkedBranch,
				"prototype":    configdomain.BranchTypePrototypeBranch,
			},
			ObservedRegex: observedRegex,
		},
	}
	candidates := gitdomain.LocalBranchNames{"prototype", "contribution", "feature", "automation/dependency", "observed", "parked"}

	have := cmd.AmendableWalkBranches(candidates, &validatedConfig)

	must.Eq(t, gitdomain.LocalBranchNames{"prototype", "feature", "parked"}, have)
}
