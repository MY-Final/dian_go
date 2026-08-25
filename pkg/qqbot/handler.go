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
	Logger        *slog.Logger
	Timeout       time.Duration
}

func (c *Context) Reply(ctx context.Context, message OutgoingMessage) (*SentMessage, error) {
	if c.Message == nil {
		return nil, ErrNotMessageEvent
	}
	return c.Messages.Reply(ctx, *c.Message, message)
}
