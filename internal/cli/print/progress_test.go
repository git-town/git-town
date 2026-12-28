package print_test

import (
	"bytes"
	"testing"

	"github.com/git-town/git-town/v24/internal/cli/print"
	"github.com/shoenig/test/must"
)

func TestProgress(t *testing.T) {
	t.Parallel()
	for _, enabled := range []bool{true, false} {
		var output bytes.Buffer
		progress := print.NewProgress(&output, enabled)
		progress.Start()
		for _, remaining := range []int{1, 4, 3, 2, 1, 0} { // opcodes get prepended after the first step
			progress.StepFinished(remaining)
		}
		progress.Clear()
		want := ""
		if enabled {
			want = "\x1b]9;4;1;0\x1b\\\x1b]9;4;1;50\x1b\\\x1b]9;4;1;66\x1b\\\x1b]9;4;1;83\x1b\\\x1b]9;4;1;100\x1b\\\x1b]9;4;0\x1b\\"
		}
		must.EqOp(t, want, output.String())
	}
}
