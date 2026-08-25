package qqbot

import (
	"context"
	"log/slog"
	"time"
)

type Context struct {
	Event         Event
	Message       *MessageEvent
	Messages      MessageService
	Groups        GroupService
	JoinApprovals JoinApprovalService
	Interactions  InteractionService
	Interaction   *InteractionEvent
	Logger        *slog.Logger
	Timeout       time.Duration
}

func (c *Context) Respond(ctx context.Context, code InteractionResponseCode) error {
	if c.Interaction == nil {
		return ErrNotInteractionEvent
	}
	if c.Interactions == nil {
		return ErrNotConfigured
	}
	return c.Interactions.Respond(ctx, *c.Interaction, code)
}

func (c *Context) Reply(ctx context.Context, message OutgoingMessage) (*SentMessage, error) {
	if c.Message == nil {
		return nil, ErrNotMessageEvent
	}
	return c.Messages.Reply(ctx, *c.Message, message)
}
