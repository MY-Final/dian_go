package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"dian_go/internal/qq/wire"
	"github.com/gorilla/websocket"
)

func TestConnectIdentifyThenResume(t *testing.T) {
	var connections atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		index := connections.Add(1)
		_ = conn.WriteJSON(wire.Payload{Op: OpHello, D: json.RawMessage(`{"heartbeat_interval":1000}`)})
		var login wire.Payload
		if err := conn.ReadJSON(&login); err != nil {
			t.Errorf("read login: %v", err)
			return
		}
		if index == 1 {
			if login.Op != OpIdentify {
				t.Errorf("first opcode = %d, want identify", login.Op)
			}
			var identify wire.IdentifyData
			_ = json.Unmarshal(login.D, &identify)
			if identify.Token != "QQBot token" || identify.Intents != 123 {
				t.Errorf("identify = %#v", identify)
			}
			_ = conn.WriteJSON(wire.Payload{Op: OpDispatch, S: 7, T: "READY", D: json.RawMessage(`{"session_id":"session-1"}`)})
			return
		}
		if login.Op != OpResume {
			t.Errorf("second opcode = %d, want resume", login.Op)
		}
		var resume wire.ResumeData
		_ = json.Unmarshal(login.D, &resume)
		if resume.Token != "token" || resume.SessionID != "session-1" || resume.Seq != 7 {
			t.Errorf("resume = %#v", resume)
		}
		_ = conn.WriteJSON(wire.Payload{Op: OpDispatch, S: 8, T: "RESUMED", D: json.RawMessage(`null`)})
	}))
	defer server.Close()

	var client *Client
	client = New(Config{URL: "ws" + server.URL[len("http"):], Token: "token", Intents: 123, MinBackoff: time.Millisecond, MaxBackoff: time.Millisecond}, func(_ context.Context, payload wire.Payload) error {
		if payload.T == "READY" {
			client.SetSession("session-1")
		}
		return nil
	}, nil)
	if err := client.connectOnce(context.Background()); err == nil {
		t.Fatal("first connection unexpectedly succeeded")
	}
	if err := client.connectOnce(context.Background()); err == nil {
		t.Fatal("second connection unexpectedly succeeded")
	}
}

func TestConnectStopsOnContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		_ = conn.WriteJSON(wire.Payload{Op: OpHello, D: json.RawMessage(`{"heartbeat_interval":1000}`)})
		select {}
	}))
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	client := New(Config{URL: "ws" + server.URL[len("http"):], Token: "token", MinBackoff: time.Millisecond, MaxBackoff: time.Millisecond}, nil, nil)
	done := make(chan error, 1)
	go func() { done <- client.Run(ctx) }()
	time.Sleep(20 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("run error = %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("gateway did not stop after context cancellation")
	}
}
