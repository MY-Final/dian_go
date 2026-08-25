package qqbot

import (
	"context"
	"encoding/json"
	"time"
)

type EventType string

const (
	EventReady          EventType = "READY"
	EventResumed        EventType = "RESUMED"
	EventGroupAtMessage EventType = "GROUP_AT_MESSAGE_CREATE"
	EventGroupMessage   EventType = "GROUP_MESSAGE_CREATE"
	EventC2CMessage     EventType = "C2C_MESSAGE_CREATE"
	EventGroupJoin      EventType = "GROUP_JOIN_REQUEST"
	EventGroupMemberAdd EventType = "GROUP_MEMBER_ADD"
	EventGroupMemberRem EventType = "GROUP_MEMBER_REMOVE"
	EventInteraction    EventType = "INTERACTION_CREATE"
)

type Event struct {
	ID         string
	Sequence   int64
	Type       EventType
	ReceivedAt time.Time
	Data       any
	Raw        json.RawMessage
}

type ConversationType string

const (
	ConversationGroup ConversationType = "group"
	ConversationC2C   ConversationType = "c2c"
	ConversationGuild ConversationType = "guild"
)

type Conversation struct {
	Type ConversationType
	ID   string
}

func (c Conversation) Key() string { return string(c.Type) + ":" + c.ID }

type User struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	Bot          bool   `json:"bot"`
	UserOpenID   string `json:"user_openid"`
	MemberOpenID string `json:"member_openid"`
	MemberRole   string `json:"member_role"`
}

type Attachment struct {
	URL         string `json:"url"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Width       int64  `json:"width"`
	Height      int64  `json:"height"`
	Size        int64  `json:"size"`
}

type MessageScene struct {
	Source string
	Ext    map[string]string
}

type MessageEvent struct {
	ID           string
	MessageSeq   int64
	Content      string
	Author       User
	Conversation Conversation
	Timestamp    time.Time
	MessageType  int
	Scene        MessageScene
	Mentions     []User
	Attachments  []Attachment
}

type JoinRequestEvent struct {
	GroupID       string
	JoinRequestID string
	MemberID      string
	Username      string
	ApplyAt       time.Time
	ApplySource   string
	InvitedBy     string
	VerifyMessage string
	RiskTips      string
}

type GroupMemberEvent struct {
	GroupID  string
	MemberID string
	UserID   string
	At       time.Time
}

type InteractionEvent struct {
	ID         string
	Type       int
	Scene      string
	ChatType   int
	GroupID    string
	MemberID   string
	UserID     string
	Timestamp  time.Time
	ButtonID   string
	ButtonData string
}

type EventHandler func(context.Context, *Context) error

type EventRegistrar interface {
	On(EventType, EventHandler)
	OnMessage(EventHandler)
}
