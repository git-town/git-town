package main_test

import (
	"path/filepath"
	"testing"

	iterateMap "github.com/git-town/git-town/tools/iterate_map"
	"github.com/shoenig/test/must"
)

func TestShouldIgnorePath(t *testing.T) {
	t.Parallel()
	tests := map[string]bool{
		filepath.Join(".git", "hooks", "foo.go"):               true,
		filepath.Join("internal", "vendor", "foo.go"):          false,
		filepath.Join("internal", "cmd", "sync.go"):            false,
		filepath.Join("vendor", "github.com", "foo", "bar.go"): true,
		"main.go":                    false,
		"vendor/github.com/foo/a.go": true,
	}
	for give, want := range tests {
		have := iterateMap.ShouldIgnorePath(give)
		must.EqOp(t, want, have)
	}
}
