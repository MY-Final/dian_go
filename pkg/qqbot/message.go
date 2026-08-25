package qqbot

import "context"

type GroupID string
type MemberID string

type Target struct {
	Type ConversationType
	ID   string
}

type Markdown struct {
	Content string `json:"content"`
}

type OutgoingMessage struct {
	Text     string
	Markdown *Markdown
}

func Text(value string) OutgoingMessage { return OutgoingMessage{Text: value} }
func MarkdownText(value string) OutgoingMessage {
	return OutgoingMessage{Markdown: &Markdown{Content: value}}
}

type SentMessage struct {
	ID      string
	Target  Target
	Content string
	Raw     []byte
}

type MessageService interface {
	Send(context.Context, Target, OutgoingMessage) (*SentMessage, error)
	Reply(context.Context, MessageEvent, OutgoingMessage) (*SentMessage, error)
}
