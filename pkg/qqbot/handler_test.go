package qqbot

import (
	"context"
	"errors"
	"log/slog"
	"testing"
)

func TestHandlerErrorDoesNotStopFollowingHandlers(t *testing.T) {
	called := false
	bot := New(DefaultConfig(), slog.Default())
	bot.services = &services{}
	bot.handlers[EventReady] = []EventHandler{
		func(context.Context, *Context) error { return errors.New("expected") },
		func(context.Context, *Context) error { called = true; return nil },
	}
	bot.handleEvent(Event{Type: EventReady})
	if !called {
		t.Fatal("following handler was not called")
	}
}
