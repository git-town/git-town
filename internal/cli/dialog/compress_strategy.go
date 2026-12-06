package dialog

import (
	"fmt"

	"github.com/git-town/git-town/v24/internal/cli/dialog/dialogcomponents"
	"github.com/git-town/git-town/v24/internal/cli/dialog/dialogcomponents/list"
	"github.com/git-town/git-town/v24/internal/cli/dialog/dialogdomain"
	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/messages"
	. "github.com/git-town/git-town/v24/pkg/prelude"
)

const (
	compressStrategyTitle = `Compress strategy`
	CompressStrategyHelp  = `
Choose how Git Town should
compose the commit message
when compressing commits.

The fixup strategy uses the message
of the first commit and discards
the messages of the other commits.

The squash strategy combines
the messages of the non-merge commits
in their original order.
If the range contains only merge commits,
it combines the merge commit messages instead.

`
)

func CompressStrategy(args Args[configdomain.CompressStrategy]) (Option[configdomain.CompressStrategy], dialogdomain.Exit, error) {
	entries := list.Entries[Option[configdomain.CompressStrategy]]{}
	if global, hasGlobal := args.Global.Get(); hasGlobal {
		entries = append(entries, list.Entry[Option[configdomain.CompressStrategy]]{
			Data: None[configdomain.CompressStrategy](),
			Text: fmt.Sprintf(messages.DialogUseGlobalValue, global),
		})
	}
	entries = append(entries, list.Entries[Option[configdomain.CompressStrategy]]{
		{
			Data: Some(configdomain.CompressStrategyFixup),
			Text: `fixup: use the first commit message and discard the rest`,
		},
		{
			Data: Some(configdomain.CompressStrategySquash),
			Text: `squash: combine commit messages`,
		},
	}...)
	defaultPos := entries.IndexOf(args.Local)
	selection, exit, err := dialogcomponents.RadioList(entries, defaultPos, compressStrategyTitle, CompressStrategyHelp, args.Inputs, args.Interactive, "compress-strategy")
	fmt.Printf(messages.CompressStrategy, dialogcomponents.FormattedOption(selection, args.Global.IsSome(), exit))
	return selection, exit, err
}
