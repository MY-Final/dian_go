package qqbot

import "context"

type AgentRequest struct {
	Event        MessageEvent
	Conversation Conversation
	Content      string
	History      []MessageEvent
}

type Agent interface {
	Handle(context.Context, AgentRequest) (OutgoingMessage, error)
}
