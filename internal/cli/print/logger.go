package print

import (
	"fmt"
	"os"
	"regexp"
	"sync"

	"github.com/git-town/git-town/v24/pkg/colors"
)

// The Logger logger logs activities of a particular component on the CLI.
type Logger struct{}

func (self Logger) Failed(failure string) {
	self.Log(colors.BoldRed().Styled(fmt.Sprintf("%v\n", failure)))
}

func (self Logger) Finished(err error) {
	if err != nil {
		self.Failed(err.Error())
	} else {
		self.Ok()
	}
}

func (self Logger) Log(text string) {
	fmt.Fprintln(os.Stderr, text)
}

func (self Logger) Ok() {
	self.Success("ok")
}

func (self Logger) Start(template string, data ...any) {
	fmt.Fprintln(os.Stderr)
	if len(data) == 0 {
		fmt.Fprint(os.Stderr, colors.Bold().Styled(template))
		return
	}
	logStartOnce.Do(func() {
		logStartRegex = regexp.MustCompile(`%(?:s|d|w)`) // Split by any of "%s", "%d", or "%w"
	})
	parts := logStartRegex.Split(template, -1)
	matches := logStartRegex.FindAllString(template, -1)
	for i := range data {
		fmt.Fprint(os.Stderr, colors.Bold().Styled(parts[i]))
		format := matches[i]
		if format == "%s" {
			fmt.Fprint(os.Stderr, colors.BoldCyan().Styled(fmt.Sprintf(format, data[i])))
		} else {
			fmt.Fprint(os.Stderr, colors.Bold().Styled(fmt.Sprintf(format, data[i])))
		}
	}
	fmt.Fprint(os.Stderr, colors.Bold().Styled(parts[len(parts)-1]))
}

func (self Logger) Success(message string) {
	self.Log(colors.BoldGreen().Styled(message))
}

var (
	logStartOnce  sync.Once
	logStartRegex *regexp.Regexp
)
