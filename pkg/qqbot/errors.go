package qqbot

import "errors"

var (
	ErrNotMessageEvent = errors.New("event is not a message event")
	ErrClosed          = errors.New("bot is closed")
)
