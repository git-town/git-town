package configdomain_test

import (
	"testing"

	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/shoenig/test/must"
)

func TestUseMessage(t *testing.T) {
	t.Parallel()

	t.Run("UseCustomMessageOr", func(t *testing.T) {
		t.Parallel()
		t.Run("WithSome", func(t *testing.T) {
			t.Parallel()
			have := configdomain.UseCustomMessageOr(Some(gitdomain.CommitMessage("foo")), configdomain.EditDefaultMessage{})
			var want configdomain.UseMessage = configdomain.UseCustomMessage{Message: "foo"}
			must.Eq(t, want, have)
		})
		t.Run("WithNone", func(t *testing.T) {
			t.Parallel()
			have := configdomain.UseCustomMessageOr(None[gitdomain.CommitMessage](), configdomain.EditDefaultMessage{})
			var want configdomain.UseMessage = configdomain.EditDefaultMessage{}
			must.Eq(t, want, have)
		})
	})

	t.Run("UseMessageWithFallbackToDefault", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			desc              string
			fallbackToDefault bool
			message           Option[gitdomain.CommitMessage]
			want              configdomain.UseMessage
		}{
			{
				desc:              "No message, no fallback",
				fallbackToDefault: false,
				message:           None[gitdomain.CommitMessage](),
				want:              configdomain.EditDefaultMessage{},
			}, {
				desc:              "No message, with fallback",
				fallbackToDefault: true,
				message:           None[gitdomain.CommitMessage](),
				want:              configdomain.UseDefaultMessage{},
			}, {
				desc:              "With message, no fallback",
				fallbackToDefault: false,
				message:           Some(gitdomain.CommitMessage("foo")),
				want:              configdomain.UseCustomMessage{Message: "foo"},
			}, {
				desc:              "With message, with fallback",
				fallbackToDefault: true,
				message:           Some(gitdomain.CommitMessage("foo")),
				want:              configdomain.UseCustomMessage{Message: "foo"},
			},
		} {
			t.Run(tc.desc, func(t *testing.T) {
				t.Parallel()
				have := configdomain.UseMessageWithFallbackToDefault(tc.message, tc.fallbackToDefault)
				must.Eq(t, tc.want, have)
			})
		}
	})
}
