package gitdomain

import "strings"

type CommitMessages []CommitMessage

func NewCommitMessages(messages ...string) CommitMessages {
	result := make(CommitMessages, len(messages))
	for m, message := range messages {
		result[m] = CommitMessage(message)
	}
	return result
}

func (self CommitMessages) Join() CommitMessage {
	messages := make([]string, len(self))
	for c, message := range self {
		messages[c] = message.String()
	}
	return CommitMessage(strings.Join(messages, "\n\n"))
}
