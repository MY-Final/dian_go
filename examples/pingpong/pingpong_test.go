package pingpong

import (
	"context"
	"testing"

	"dian_go/pkg/qqbot"
)

type registrar struct{ handler qqbot.EventHandler }

func (r *registrar) On(qqbot.EventType, qqbot.EventHandler) {}
func (r *registrar) OnMessage(handler qqbot.EventHandler)   { r.handler = handler }

type messageService struct{ reply string }

func (s *messageService) Send(context.Context, qqbot.Target, qqbot.OutgoingMessage) (*qqbot.SentMessage, error) {
	return nil, nil
}
func (s *messageService) Reply(_ context.Context, _ qqbot.MessageEvent, message qqbot.OutgoingMessage) (*qqbot.SentMessage, error) {
	s.reply = message.Text
	return &qqbot.SentMessage{}, nil
}

func TestPluginRepliesPong(t *testing.T) {
	var events registrar
	plugin := New()
	if err := plugin.Setup(qqbot.PluginContext{Events: &events}); err != nil {
		t.Fatal(err)
	}
	service := &messageService{}
	message := qqbot.MessageEvent{Content: "ping", Conversation: qqbot.Conversation{Type: qqbot.ConversationGroup, ID: "group"}}
	if err := events.handler(context.Background(), &qqbot.Context{Message: &message, Messages: service}); err != nil {
		t.Fatal(err)
	}
	if service.reply != "pong" {
		t.Fatalf("reply = %q", service.reply)
	}
}
