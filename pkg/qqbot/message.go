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

type Keyboard struct {
	ID      string           `json:"id,omitempty"`
	Content *KeyboardContent `json:"content,omitempty"`
}

type KeyboardContent struct {
	Rows []KeyboardRow `json:"rows,omitempty"`
}

type KeyboardRow struct {
	Buttons []KeyboardButton `json:"buttons,omitempty"`
}

type KeyboardButton struct {
	ID         string       `json:"id,omitempty"`
	RenderData ButtonRender `json:"render_data"`
	Action     ButtonAction `json:"action"`
}

type ButtonRender struct {
	Label        string `json:"label"`
	VisitedLabel string `json:"visited_label,omitempty"`
	Style        int    `json:"style,omitempty"`
}

type ButtonAction struct {
	Type       int              `json:"type"`
	Permission ButtonPermission `json:"permission"`
	Data       string           `json:"data"`
	Enter      bool             `json:"enter,omitempty"`
	Reply      bool             `json:"reply,omitempty"`
}

type ButtonPermission struct {
	Type           int      `json:"type"`
	SpecifyUserIDs []string `json:"specify_user_ids,omitempty"`
}

type OutgoingMessage struct {
	Text     string
	Markdown *Markdown
	Keyboard *Keyboard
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
