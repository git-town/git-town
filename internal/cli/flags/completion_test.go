package flags_test

import (
	"testing"

	"github.com/git-town/git-town/v24/internal/cli/flags"
	"github.com/shoenig/test/must"
	"github.com/spf13/cobra"
)

func TestFilenameFlags(t *testing.T) {
	t.Parallel()
	addBodyFileFlag, _ := flags.ProposalBodyFile()
	addMessageFileFlag, _ := flags.CommitMessageFile()
	tests := map[string]flags.AddFunc{
		"body-file":    addBodyFileFlag,
		"message-file": addMessageFileFlag,
	}
	for flagName, addFlag := range tests {
		t.Run(flagName, func(t *testing.T) {
			t.Parallel()
			cmd := cobra.Command{}
			addFlag(&cmd)
			_, isFilename := cmd.Flags().Lookup(flagName).Annotations[cobra.BashCompFilenameExt]
			must.True(t, isFilename)
		})
	}
}

func TestFlagValueCompletions(t *testing.T) {
	t.Parallel()
	addOrderFlag, _ := flags.Order()
	addCompressStrategyFlag, _ := flags.CompressStrategy()
	addShipStrategyFlag, _ := flags.ShipStrategy()
	addBranchTypeFlag, _ := flags.BranchType()
	tests := []struct {
		addFlag  flags.AddFunc
		flagName string
		testName string
		want     []cobra.Completion
	}{
		{
			addFlag:  addOrderFlag,
			flagName: "order",
			testName: "order",
			want:     []cobra.Completion{"asc", "desc"},
		},
		{
			addFlag:  addCompressStrategyFlag,
			flagName: "strategy",
			testName: "compress strategy",
			want:     []cobra.Completion{"fixup", "squash"},
		},
		{
			addFlag:  addShipStrategyFlag,
			flagName: "strategy",
			testName: "ship strategy",
			want:     []cobra.Completion{"api", "always-merge", "fast-forward", "squash-merge"},
		},
		{
			addFlag:  addBranchTypeFlag,
			flagName: "type",
			testName: "branch type",
			want:     []cobra.Completion{"main", "perennial", "feature", "parked", "contribution", "observed", "prototype"},
		},
	}
	for _, test := range tests {
		t.Run(test.testName, func(t *testing.T) {
			t.Parallel()
			cmd := cobra.Command{}
			test.addFlag(&cmd)
			completionFunc, hasCompletionFunc := cmd.GetFlagCompletionFunc(test.flagName)
			must.True(t, hasCompletionFunc)
			have, directive := completionFunc(&cmd, []string{}, "")
			must.Eq(t, test.want, have)
			must.EqOp(t, cobra.ShellCompDirectiveNoFileComp, directive)
		})
	}
}
