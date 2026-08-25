package normalize

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"dian_go/internal/qq/wire"
)

func fixturePayload(t *testing.T, name string) wire.Payload {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "events", name))
	if err != nil {
		t.Fatal(err)
	}
	return wire.Payload{Op: 0, T: "GROUP_AT_MESSAGE_CREATE", D: data}
}

func TestMessageEventNormalizesGroupMessage(t *testing.T) {
	value, err := MessageEvent("GROUP_AT_MESSAGE_CREATE", fixturePayload(t, "group_at_message.json"))
	if err != nil {
		t.Fatal(err)
	}
	if value.Content != "ping" || value.GroupOpenID != "group-openid" || value.Author.MemberOpenID != "member-openid" {
		t.Fatalf("unexpected group message: %#v", value)
	}
	if value.Scene.Ext["msg_idx"] != "message-index-1" {
		t.Fatalf("scene extensions = %#v", value.Scene.Ext)
	}
}

func TestMessageEventNormalizesC2CMessage(t *testing.T) {
	payload := fixturePayload(t, "c2c_message.json")
	value, err := MessageEvent("C2C_MESSAGE_CREATE", payload)
	if err != nil {
		t.Fatal(err)
	}
	if value.UserOpenID != "user-openid" || value.GroupOpenID != "" {
		t.Fatalf("unexpected c2c message: %#v", value)
	}
}

func TestJoinAndMemberEvents(t *testing.T) {
	join, err := JoinRequest(wire.Payload{D: json.RawMessage(`{"group_openid":"g","join_request_id":"r","member_openid":"m","apply_at":"2026-08-25T12:00:00+08:00","verify_info":{"verify_message":"hello"}}`)})
	if err != nil || join.GroupID != "g" || join.VerifyMessage != "hello" {
		t.Fatalf("join = %#v, err = %v", join, err)
	}
	member, err := MemberEvent(wire.Payload{D: json.RawMessage(`{"timestamp":1787630400,"group_openid":"g","member_openid":"m","user_openid":"u"}`)})
	if err != nil || member.GroupID != "g" || member.MemberID != "m" {
		t.Fatalf("member = %#v, err = %v", member, err)
	}
}

func TestInteractionEventNormalizesButtonCallback(t *testing.T) {
	value, err := InteractionEvent(wire.Payload{D: json.RawMessage(`{
		"id":"interaction-id",
		"type":11,"scene":"group","chat_type":1,"group_openid":"group-openid",
		"group_member_openid":"member-openid","timestamp":"2026-08-25T12:00:00+08:00",
		"data":{"type":11,"resolved":{"button_id":"yes","button_data":"votemute:1:yes"}}
	}`)})
	if err != nil {
		t.Fatal(err)
	}
	if value.ID != "interaction-id" || value.Type != 11 || value.GroupID != "group-openid" || value.MemberID != "member-openid" || value.ButtonID != "yes" || value.ButtonData != "votemute:1:yes" {
		t.Fatalf("unexpected interaction: %#v", value)
	}
}
