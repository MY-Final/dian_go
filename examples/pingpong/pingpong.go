package pingpong

import (
	"context"

	"dian_go/pkg/qqbot"
)

type Plugin struct{}

func New() *Plugin             { return &Plugin{} }
func (p *Plugin) Name() string { return "pingpong" }

func (p *Plugin) Setup(ctx qqbot.PluginContext) error {
	ctx.Events.OnMessage(func(callContext context.Context, eventContext *qqbot.Context) error {
		if eventContext.Message == nil || eventContext.Message.Content != "ping" {
			return nil
		}
		_, err := eventContext.Reply(callContext, qqbot.Text("pong"))
		return err
	})
	return nil
}

func (p *Plugin) Close(context.Context) error { return nil }
