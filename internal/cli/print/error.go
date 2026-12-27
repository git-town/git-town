package print

import (
	"fmt"
	"os"

	"github.com/git-town/git-town/v24/pkg/colors"
)

// Error prints the given error message to the console.
func Error(err error) {
	fmt.Fprintln(os.Stderr, colors.BoldRed().Styled("\nError: "+err.Error()+"\n"))
}
