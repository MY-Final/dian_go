package qqbot

import "errors"

var (
	ErrNotMessageEvent     = errors.New("event is not a message event")
	ErrNotInteractionEvent = errors.New("event is not an interaction event")
	ErrNotConfigured       = errors.New("required service is not configured")
	ErrClosed              = errors.New("bot is closed")
)
