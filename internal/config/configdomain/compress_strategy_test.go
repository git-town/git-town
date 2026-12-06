package configdomain_test

import (
	"testing"

	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/gohacks/stringss"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/shoenig/test/must"
)

func TestParseCompressStrategy(t *testing.T) {
	t.Parallel()

	t.Run("acceptable content", func(t *testing.T) {
		t.Parallel()
		tests := map[stringss.Trimmed]Option[configdomain.CompressStrategy]{
			"":       None[configdomain.CompressStrategy](),
			"fixup":  Some(configdomain.CompressStrategyFixup),
			"Fixup":  Some(configdomain.CompressStrategyFixup),
			"FIXUP":  Some(configdomain.CompressStrategyFixup),
			"squash": Some(configdomain.CompressStrategySquash),
			"Squash": Some(configdomain.CompressStrategySquash),
			"SQUASH": Some(configdomain.CompressStrategySquash),
		}
		for give, want := range tests {
			have, err := configdomain.ParseCompressStrategy(give, "test")
			must.NoError(t, err)
			must.Eq(t, want, have)
		}
	})

	t.Run("invalid value", func(t *testing.T) {
		t.Parallel()
		_, err := configdomain.ParseCompressStrategy("zonk", "test")
		must.Error(t, err)
	})
}
