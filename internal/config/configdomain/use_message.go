package configdomain

import (
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	. "github.com/git-town/git-town/v24/pkg/prelude"
)

// UseMessage indicates how to set commit message.
// The following variants are supported:
// - EditDefaultMessage
// - UseCustomMessage
// - UseDefaultMessage
//
// See `--message`, `--edit` and `--no-edit` flags in `git commit` and `git merge`.
//
//sumtype:decl
type UseMessage interface {
	isUseMessage()
}

// UseCustomMessageOr returns UseCustomMessage with the given message if it is Some, or other.
func UseCustomMessageOr(message Option[gitdomain.CommitMessage], other UseMessage) UseMessage { //nolint:ireturn
	if m, has := message.Get(); has {
		return UseCustomMessage{Message: m}
	}
	return other
}

// UseMessageWithFallbackToDefault returns UseMessage based on an optional message and fallbackToDefault.
// - If message is Some(...) then this is UseCustomMessage{Message: ...}.
// - If message is None and fallbackToDefault then this is UseDefaultMessage{}.
// - If message is None and !fallbackToDefault then this is EditDefaultMessage{}.
func UseMessageWithFallbackToDefault(message Option[gitdomain.CommitMessage], fallbackToDefault bool) UseMessage { //nolint:ireturn
	if fallbackToDefault {
		return UseCustomMessageOr(message, UseDefaultMessage{})
	}
	return UseCustomMessageOr(message, EditDefaultMessage{})
}

// EditDefaultMessage indicates that the default message should be edited.
type EditDefaultMessage struct{}

func (self EditDefaultMessage) isUseMessage() {}

// UseCustomMessage indicates that the custom message should be used as is without opening an editor.
type UseCustomMessage struct {
	Message gitdomain.CommitMessage
}

func (self UseCustomMessage) isUseMessage() {}

// UseDefaultMessage indicates that the default message should be used as is without opening an editor.
type UseDefaultMessage struct{}

func (self UseDefaultMessage) isUseMessage() {}
