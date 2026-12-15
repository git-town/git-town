package main_test

import (
	"path/filepath"
	"testing"

	formatSelf "github.com/git-town/git-town/tools/format_self"
	"github.com/shoenig/test/must"
)

func TestFormatSelf(t *testing.T) {
	t.Parallel()

	t.Run("FormatFileContent", func(t *testing.T) {
		t.Parallel()
		t.Run("unformatted, non-pointer receiver", func(t *testing.T) {
			t.Parallel()
			give := `
package main
type Foo struct{}
func (f Foo) Bar() {
	// ...
}`
			want := `
package main
type Foo struct{}
func (self Foo) Bar() {
	// ...
}`
			have := formatSelf.FormatFileContent(give)
			must.EqOp(t, want, have)
		})
		t.Run("unformatted, pointer receiver", func(t *testing.T) {
			t.Parallel()
			give := `
package main
type Foo struct{}
func (f *Foo) Bar() {
	fmt.Println("")
}`
			have := formatSelf.FormatFileContent(give)
			want := `
package main
type Foo struct{}
func (self *Foo) Bar() {
	fmt.Println("")
}`
			must.EqOp(t, want, have)
		})
		t.Run("unformatted, generic method", func(t *testing.T) {
			t.Parallel()
			give := `
package main
type WithPrevious struct{}
func (c *WithPrevious[T]) Initialized() bool {
        return c.initialized
}`
			have := formatSelf.FormatFileContent(give)
			want := `
package main
type WithPrevious struct{}
func (self *WithPrevious[T]) Initialized() bool {
        return c.initialized
}`
			must.EqOp(t, want, have)
		})
		t.Run("already formatted", func(t *testing.T) {
			t.Parallel()
			give := `
			package main
			type Foo struct{}
			func (self Foo) Bar() {
				fmt.Println("")
			}
			`
			have := formatSelf.FormatFileContent(give)
			must.EqOp(t, give, have)
		})
	})

	t.Run("FormatLine", func(t *testing.T) {
		t.Parallel()
		tests := map[string]string{
			"	if err != nil {": "	if err != nil {",
			"func (bcs *BackendCommands) CommentOutSquashCommitMessage(prefix string) error {": "func (self *BackendCommands) CommentOutSquashCommitMessage(prefix string) error {",
			"func (c *Counter) Count() int {":                                                  "func (self *Counter) Count() int {",
		}
		for give, want := range tests {
			have := formatSelf.FormatLine(give)
			must.EqOp(t, want, have)
		}
	})

	t.Run("IsGoFile", func(t *testing.T) {
		t.Parallel()
		tests := map[string]bool{
			"/foo/bar.go":      true,
			"/foo/bar.go.md":   false,
			"/foo/bar.md":      false,
			"/foo/bar_test.go": false,
		}
		for give, want := range tests {
			have := formatSelf.IsGoFile(give)
			must.EqOp(t, want, have)
		}
	})

	t.Run("IsIgnoredPath", func(t *testing.T) {
		t.Parallel()
		tests := map[string]bool{
			filepath.Join("internal", "cli", "dialog", "switch_branch.go"):       true,
			filepath.Join("internal", "cli", "dialog", "switch_branch_other.go"): false,
			filepath.Join("internal", "config", "configdomain", "offline.go"):    true,
			filepath.Join("internal", "gohacks", "slice", "natural_sort.go"):     true,
			filepath.Join("internal", "vendor", "foo.go"):                        false,
			filepath.Join("tools", "stats_release", "main.go"):                   true,
			filepath.Join("tools", "tests_sorted", "matcher", "matcher.go"):      true,
			filepath.Join("vendor", "github.com", "foo", "bar.go"):               true,
			"internal/cli/dialog/switch_branch.go":                               true,
			"main.go":                                                            false,
		}
		for give, want := range tests {
			have := formatSelf.IsIgnoredPath(give)
			must.EqOp(t, want, have)
		}
	})
}
