package qqbot_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"dian_go/pkg/qqbot"
	"github.com/gorilla/websocket"
)

type interactionTestPlugin struct {
	done chan struct{}
}

func (p *interactionTestPlugin) Name() string { return "interaction-test" }
func (p *interactionTestPlugin) Setup(ctx qqbot.PluginContext) error {
	ctx.Events.On(qqbot.EventInteraction, func(callContext context.Context, eventContext *qqbot.Context) error {
		if eventContext.Interaction == nil || eventContext.Interaction.ButtonData != "vote:yes" {
			return nil
		}
		if err := eventContext.Respond(callContext, qqbot.InteractionOK); err != nil {
			return err
		}
		close(p.done)
		return nil
	})
	return nil
}
func (p *interactionTestPlugin) Close(context.Context) error { return nil }

func TestBotRoutesInteractionAndAcknowledgesIt(t *testing.T) {
	acknowledged := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/app/getAppAccessToken":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"access-token","expires_in":7200}`))
		case r.Method == http.MethodPut && r.URL.Path == "/interactions/interaction-id":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode acknowledgement: %v", err)
			}
			if body["code"] != float64(0) {
				t.Errorf("acknowledgement = %#v", body)
			}
			close(acknowledged)
			w.WriteHeader(http.StatusNoContent)
		default:
			if r.URL.Path != "/websocket" {
				http.NotFound(w, r)
			}
		}
		if r.URL.Path != "/websocket" {
			return
		}
		upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		_ = conn.WriteJSON(map[string]any{"op": 10, "d": map[string]any{"heartbeat_interval": 1000}})
		var identify map[string]any
		if err := conn.ReadJSON(&identify); err != nil {
			return
		}
		_ = conn.WriteJSON(map[string]any{"op": 0, "s": 1, "t": "READY", "d": map[string]any{"session_id": "session-1"}})
		_ = conn.WriteJSON(map[string]any{"op": 0, "s": 2, "t": "INTERACTION_CREATE", "d": map[string]any{
			"id": "interaction-id", "type": 11, "scene": "group", "chat_type": 1, "group_openid": "group-openid", "group_member_openid": "member-openid",
			"data": map[string]any{"type": 11, "resolved": map[string]any{"button_id": "yes", "button_data": "vote:yes"}},
		}})
		<-time.After(200 * time.Millisecond)
	}))
	defer server.Close()

	cfg := qqbot.DefaultConfig()
	cfg.AppID, cfg.ClientSecret = "app", "secret"
	cfg.APIBaseURL = server.URL
	cfg.GatewayURL = "ws" + strings.TrimPrefix(server.URL, "http") + "/websocket"
	cfg.Reconnect.MinDelay = qqbot.Duration(time.Millisecond)
	cfg.Reconnect.MaxDelay = qqbot.Duration(time.Millisecond)
	plugin := &interactionTestPlugin{done: make(chan struct{})}
	bot := qqbot.New(cfg, nil)
	if err := bot.Register(plugin); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	runDone := make(chan error, 1)
	go func() { runDone <- bot.Run(ctx) }()
	select {
	case <-acknowledged:
	case <-time.After(3 * time.Second):
		t.Fatal("interaction was not acknowledged")
	}
	cancel()
	select {
	case <-runDone:
	case <-time.After(time.Second):
		t.Fatal("bot did not stop")
	}
}

type fastLanePlugin struct {
	messageStarted chan struct{}
	messageRelease chan struct{}
	acknowledged   chan struct{}
}

func (p *fastLanePlugin) Name() string { return "interaction-fast-lane-test" }

func (p *fastLanePlugin) Setup(ctx qqbot.PluginContext) error {
	ctx.Events.OnMessage(func(context.Context, *qqbot.Context) error {
		close(p.messageStarted)
		<-p.messageRelease
		return nil
	})
	ctx.Events.On(qqbot.EventInteraction, func(callContext context.Context, eventContext *qqbot.Context) error {
		if eventContext.Interaction == nil || eventContext.Interaction.ButtonData != "fast" {
			return nil
		}
		if err := eventContext.Respond(callContext, qqbot.InteractionOK); err != nil {
			return err
		}
		close(p.acknowledged)
		return nil
	})
	return nil
}

func (p *fastLanePlugin) Close(context.Context) error { return nil }

func TestInteractionDoesNotWaitBehindSlowGroupMessage(t *testing.T) {
	plugin := &fastLanePlugin{
		messageStarted: make(chan struct{}),
		messageRelease: make(chan struct{}),
		acknowledged:   make(chan struct{}),
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/app/getAppAccessToken":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"access-token","expires_in":7200}`))
		case r.Method == http.MethodPut && r.URL.Path == "/interactions/interaction-id":
			w.WriteHeader(http.StatusNoContent)
		default:
			if r.URL.Path != "/websocket" {
				http.NotFound(w, r)
				return
			}
			upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
			conn, err := upgrader.Upgrade(w, r, nil)
			if err != nil {
				return
			}
			defer conn.Close()
			_ = conn.WriteJSON(map[string]any{"op": 10, "d": map[string]any{"heartbeat_interval": 1000}})
			var identify map[string]any
			if err := conn.ReadJSON(&identify); err != nil {
				return
			}
			_ = conn.WriteJSON(map[string]any{"op": 0, "s": 1, "t": "READY", "d": map[string]any{"session_id": "session-1"}})
			_ = conn.WriteJSON(map[string]any{"id": "message-id", "op": 0, "s": 2, "t": "GROUP_MESSAGE_CREATE", "d": map[string]any{
				"id": "message-id", "msg_seq": 1, "content": "slow", "group_openid": "group-openid",
				"author":    map[string]any{"user_openid": "user-openid", "member_openid": "member-openid"},
				"timestamp": "2026-08-25T13:00:00+08:00", "message_scene": map[string]any{"ext": []string{}},
			}})
			select {
			case <-plugin.messageStarted:
			case <-time.After(time.Second):
				return
			}
			_ = conn.WriteJSON(map[string]any{"id": "interaction-id", "op": 0, "s": 3, "t": "INTERACTION_CREATE", "d": map[string]any{
				"type": 11, "scene": "group", "chat_type": 1, "group_openid": "group-openid", "group_member_openid": "member-openid",
				"data": map[string]any{"type": 11, "resolved": map[string]any{"button_id": "fast", "button_data": "fast"}},
			}})
		}
	}))
	defer server.Close()

	cfg := qqbot.DefaultConfig()
	cfg.AppID, cfg.ClientSecret = "app", "secret"
	cfg.APIBaseURL = server.URL
	cfg.GatewayURL = "ws" + strings.TrimPrefix(server.URL, "http") + "/websocket"
	cfg.Reconnect.MinDelay = qqbot.Duration(time.Millisecond)
	cfg.Reconnect.MaxDelay = qqbot.Duration(time.Millisecond)
	bot := qqbot.New(cfg, nil)
	if err := bot.Register(plugin); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	runDone := make(chan error, 1)
	go func() { runDone <- bot.Run(ctx) }()
	select {
	case <-plugin.acknowledged:
	case <-time.After(time.Second):
		close(plugin.messageRelease)
		cancel()
		t.Fatal("interaction acknowledgement waited behind group message")
	}
	close(plugin.messageRelease)
	cancel()
	select {
	case <-runDone:
	case <-time.After(time.Second):
		t.Fatal("bot did not stop")
	}
}
