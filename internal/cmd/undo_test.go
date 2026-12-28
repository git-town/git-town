package cmd_test

import (
	"bytes"
	"testing"

	"github.com/git-town/git-town/v24/internal/cmd"
	"github.com/shoenig/test/must"
)

func TestUndoForceHelp(t *testing.T) {
	t.Parallel()

	command := cmd.UndoCmd()
	var output bytes.Buffer
	command.SetOut(&output)
	command.SetArgs([]string{"--help"})

	must.NoError(t, command.Execute())
	must.StrContains(t, output.String(), "deletes branches that received new commits")
	must.StrContains(t, output.String(), "discards uncommitted changes during failed walk --amend recovery")
}
