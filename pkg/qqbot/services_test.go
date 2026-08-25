package qqbot

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"dian_go/internal/qq/api"
)

type testToken string

func (t testToken) Token(context.Context) (string, error) { return string(t), nil }

func TestServicesSendAndReply(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "QQBot token" {
			t.Errorf("authorization = %q", r.Header.Get("Authorization"))
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		switch r.URL.Path {
		case "/v2/groups/group/messages":
			if body["content"] != "hello" || body["msg_type"] != float64(0) {
				t.Errorf("group body = %#v", body)
			}
		case "/v2/users/user/messages":
			if body["content"] != "pong" || body["msg_id"] != "message-id" || body["msg_seq"] != float64(1) {
				t.Errorf("c2c reply body = %#v", body)
			}
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"sent-id","content":"reply"}`))
	}))
	defer server.Close()

	client := &api.Client{BaseURL: server.URL, HTTPClient: server.Client(), Token: testToken("token")}
	service := &services{api: client}
	if _, err := service.Send(context.Background(), Target{Type: ConversationGroup, ID: "group"}, Text("hello")); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Reply(context.Background(), MessageEvent{ID: "message-id", Conversation: Conversation{Type: ConversationC2C, ID: "user"}}, Text("pong")); err != nil {
		t.Fatal(err)
	}
}

func TestServicesRejectInvalidMessagesAndTargets(t *testing.T) {
	service := &services{}
	if _, err := service.Send(context.Background(), Target{Type: ConversationGroup, ID: "g"}, OutgoingMessage{}); err == nil {
		t.Fatal("empty message was accepted")
	}
	if _, err := service.Send(context.Background(), Target{Type: ConversationGuild, ID: "g"}, Text("x")); err == nil {
		t.Fatal("unsupported target was accepted")
	}
}

func TestServicesEncodeKeyboardAndAcknowledgeInteraction(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v2/groups/g/messages":
			keyboard := body["keyboard"].(map[string]any)
			content := keyboard["content"].(map[string]any)
			rows := content["rows"].([]any)
			buttons := rows[0].(map[string]any)["buttons"].([]any)
			if buttons[0].(map[string]any)["id"] != "yes" {
				t.Errorf("keyboard = %#v", keyboard)
			}
		case r.Method == http.MethodPut && r.URL.Path == "/interactions/interaction-id":
			if body["code"] != float64(0) {
				t.Errorf("interaction body = %#v", body)
			}
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Write([]byte(`{}`))
	}))
	defer server.Close()

	client := &api.Client{BaseURL: server.URL, HTTPClient: server.Client(), Token: testToken("token")}
	service := &services{api: client}
	message := OutgoingMessage{Text: "vote", Keyboard: &Keyboard{Content: &KeyboardContent{Rows: []KeyboardRow{{Buttons: []KeyboardButton{{ID: "yes", Action: ButtonAction{Type: 1, Data: "yes"}}}}}}}}
	if _, err := service.Send(context.Background(), Target{Type: ConversationGroup, ID: "g"}, message); err != nil {
		t.Fatal(err)
	}
	if err := service.Respond(context.Background(), InteractionEvent{ID: "interaction-id", Type: 11}, InteractionOK); err != nil {
		t.Fatal(err)
	}
}

func TestGroupAndJoinAdministrationServices(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v2/groups/g/restrict_chat_setting":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if len(body["members"].([]any)) != 1 {
				t.Errorf("mute body = %#v", body)
			}
		case r.Method == http.MethodGet && r.URL.Path == "/v2/groups/g/restrict_chat_setting":
			w.Write([]byte(`{"global_rule":{"mode":"none"},"members":[]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v2/groups/g/join_request_list":
			if r.URL.Query().Get("cursor") != "next" || r.URL.Query().Get("limit") != "10" {
				t.Errorf("query = %s", r.URL.RawQuery)
			}
			w.Write([]byte(`{"list":[{"join_request_id":"request","member_openid":"member","username":"user","apply_at":"2026-08-25T12:00:00+08:00","verify_info":{"verify_message":"ok"}}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v2/groups/g/approval_join_request/member":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["op"] != "approve" || body["join_request_id"] != "request" {
				t.Errorf("approval body = %#v", body)
			}
		default:
			t.Errorf("unexpected admin request: %s %s", r.Method, r.URL.String())
		}
	}))
	defer server.Close()
	client := &api.Client{BaseURL: server.URL, HTTPClient: server.Client(), Token: testToken("token")}
	service := &services{api: client}
	if err := service.Mute(context.Background(), "g", "m", time.Date(2026, 8, 25, 12, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	if _, err := service.GetMuteStatus(context.Background(), "g"); err != nil {
		t.Fatal(err)
	}
	requests, err := service.List(context.Background(), JoinRequestQuery{GroupID: "g", Page: "next", Limit: 10})
	if err != nil || len(requests) != 1 || requests[0].JoinRequestID != "request" {
		t.Fatalf("requests = %#v, err = %v", requests, err)
	}
	if err := service.Approve(context.Background(), requests[0]); err != nil {
		t.Fatal(err)
	}
}
