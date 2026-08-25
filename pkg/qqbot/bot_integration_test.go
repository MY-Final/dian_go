package qqbot_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"dian_go/examples/pingpong"
	"dian_go/pkg/qqbot"
	"github.com/gorilla/websocket"
)

func TestBotGroupPingPongWithLocalQQServer(t *testing.T) {
	reply := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/app/getAppAccessToken" {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"access_token":"access-token","expires_in":7200}`))
			return
		}
		if r.URL.Path == "/v2/groups/group-openid/messages" {
			var body struct {
				Content string `json:"content"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			reply <- body.Content
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"id":"reply-id","content":"pong"}`))
			return
		}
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
		_ = conn.WriteJSON(map[string]any{"op": 0, "s": 2, "t": "GROUP_AT_MESSAGE_CREATE", "d": map[string]any{
			"id": "message-1", "author": map[string]any{"id": "user", "member_openid": "member", "bot": false}, "content": "ping", "group_openid": "group-openid", "message_type": 0,
			"message_scene": map[string]any{"ext": []string{"msg_idx=idx-1"}},
		}})
		<-time.After(100 * time.Millisecond)
	}))
	defer server.Close()

	cfg := qqbot.DefaultConfig()
	cfg.AppID, cfg.ClientSecret = "app", "secret"
	cfg.APIBaseURL = server.URL
	cfg.GatewayURL = "ws" + strings.TrimPrefix(server.URL, "http") + "/websocket"
	cfg.Reconnect.MinDelay = qqbot.Duration(time.Millisecond)
	cfg.Reconnect.MaxDelay = qqbot.Duration(time.Millisecond)
	bot := qqbot.New(cfg, nil)
	if err := bot.Register(pingpong.New()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- bot.Run(ctx) }()
	select {
	case got := <-reply:
		if got != "pong" {
			t.Fatalf("reply = %q", got)
		}
		cancel()
	case <-time.After(3 * time.Second):
		cancel()
		t.Fatal("did not receive pong")
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("bot did not stop")
	}
}
