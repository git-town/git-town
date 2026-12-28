package configdomain_test

import (
	"testing"

	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/gohacks/stringss"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/shoenig/test/must"
)

func TestParseOutputFormat(t *testing.T) {
	t.Parallel()

	t.Run("unsupported formats", func(t *testing.T) {
		t.Parallel()
		for _, give := range []string{"json-v2", "yaml", "text"} {
			_, err := configdomain.ParseOutputFormat(stringss.Trimmed(give), "--format flag")
			must.ErrorContains(t, err, `unsupported output format "`+give+`" in --format flag`)
		}
	})

	t.Run("valid formats", func(t *testing.T) {
		t.Parallel()
		tests := map[string]Option[configdomain.OutputFormat]{
			"":        None[configdomain.OutputFormat](),
			"json":    Some(configdomain.OutputFormatJSON),
			"JSON":    Some(configdomain.OutputFormatJSON),
			"json-v1": Some(configdomain.OutputFormatJSONV1),
		}
		for give, want := range tests {
			have, err := configdomain.ParseOutputFormat(stringss.Trimmed(give), "test")
			must.NoError(t, err)
			must.Eq(t, want, have)
		}
	})
}
