package configdomain

import (
	"fmt"
	"strings"

	"github.com/git-town/git-town/v24/internal/gohacks/stringss"
	"github.com/git-town/git-town/v24/internal/messages"
	. "github.com/git-town/git-town/v24/pkg/prelude"
)

// OutputFormat describes a machine-readable output format requested via the "--format" flag.
// The version is encoded in the format name.
type OutputFormat string

func (self OutputFormat) String() string {
	return string(self)
}

const (
	OutputFormatJSON   OutputFormat = "json"    // identical to json-v1
	OutputFormatJSONV1 OutputFormat = "json-v1" // version 1 of the JSON schema
)

var OutputFormatValues = []OutputFormat{
	OutputFormatJSON,
	OutputFormatJSONV1,
}

func ParseOutputFormat(value stringss.Trimmed, source string) (Option[OutputFormat], error) {
	text := strings.ToLower(value.String())
	if text == "" {
		return None[OutputFormat](), nil
	}
	for _, format := range OutputFormatValues {
		if text == format.String() {
			return Some(format), nil
		}
	}
	return None[OutputFormat](), fmt.Errorf(messages.OutputFormatUnsupported, value, source, OutputFormatValues)
}
