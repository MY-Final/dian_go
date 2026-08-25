package qqbot

import (
	"context"
	"log/slog"
)

type Plugin interface {
	Name() string
	Setup(PluginContext) error
	Close(context.Context) error
}

type IntentProvider interface {
	RequiredIntents() uint64
}

type PluginContext struct {
	Events        EventRegistrar
	Messages      MessageService
	Groups        GroupService
	JoinApprovals JoinApprovalService
	Interactions  InteractionService
	Storage       Storage
	Logger        *slog.Logger
	Config        map[string]any
}
