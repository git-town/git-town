package configdomain

import (
	"fmt"
	"strings"

	"github.com/git-town/git-town/v24/internal/gohacks/stringss"
	"github.com/git-town/git-town/v24/internal/messages"
	. "github.com/git-town/git-town/v24/pkg/prelude"
)

const (
	CompressStrategyFixup  CompressStrategy = "fixup"
	CompressStrategySquash CompressStrategy = "squash"
)

// CompressStrategy defines legal values for the "compress-strategy" configuration setting.
type CompressStrategy string

func (self CompressStrategy) String() string {
	return string(self)
}

// CompressStrategies provides all valid compress strategies.
func CompressStrategies() []CompressStrategy {
	return []CompressStrategy{
		CompressStrategyFixup,
		CompressStrategySquash,
	}
}

func ParseCompressStrategy(text stringss.Trimmed, source string) (Option[CompressStrategy], error) {
	if text == "" {
		return None[CompressStrategy](), nil
	}
	lower := strings.ToLower(text.String())
	for _, compressStrategy := range CompressStrategies() {
		if compressStrategy.String() == lower {
			return Some(compressStrategy), nil
		}
	}
	return None[CompressStrategy](), fmt.Errorf(messages.ConfigCompressStrategyUnknown, source, text)
}
