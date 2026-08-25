package normalize

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"dian_go/internal/qq/wire"
)

type User struct {
	ID, Username, UserOpenID, MemberOpenID, MemberRole string
	Bot                                                bool
}

type Attachment struct {
	URL, Filename, ContentType string
	Width, Height, Size        int64
}

type Scene struct {
	Source string
	Ext    map[string]string
}

type Message struct {
	ID          string
	MessageSeq  int64
	Content     string
	Author      User
	GroupOpenID string
	UserOpenID  string
	Timestamp   time.Time
	MessageType int
	Scene       Scene
	Mentions    []User
	Attachments []Attachment
}

type Join struct {
	GroupID, JoinRequestID, MemberID, Username, ApplySource, InvitedBy, VerifyMessage, RiskTips string
	ApplyAt                                                                                     time.Time
}

type Member struct {
	GroupID, MemberID, UserID string
	At                        time.Time
}

type Interaction struct {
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

type RawUser struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	Bot          bool   `json:"bot"`
	UserOpenID   string `json:"user_openid"`
	MemberOpenID string `json:"member_openid"`
	MemberRole   string `json:"member_role"`
}

type RawAttachment struct {
	URL         string `json:"url"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Width       int64  `json:"width"`
	Height      int64  `json:"height"`
	Size        int64  `json:"size"`
}

type RawScene struct {
	Source string   `json:"source"`
	Ext    []string `json:"ext"`
}

type RawMessage struct {
	ID          string          `json:"id"`
	MsgSeq      int64           `json:"msg_seq"`
	Content     string          `json:"content"`
	Author      RawUser         `json:"author"`
	GroupOpenID string          `json:"group_openid"`
	Timestamp   string          `json:"timestamp"`
	MessageType int             `json:"message_type"`
	Scene       RawScene        `json:"message_scene"`
	Mentions    []RawUser       `json:"mentions"`
	Attachments []RawAttachment `json:"attachments"`
}

type RawJoinRequest struct {
	GroupOpenID   string `json:"group_openid"`
	JoinRequestID string `json:"join_request_id"`
	MemberOpenID  string `json:"member_openid"`
	Username      string `json:"username"`
	ApplyAt       string `json:"apply_at"`
	ApplySource   string `json:"apply_source"`
	InvitedBy     string `json:"invited_by"`
	RiskTips      string `json:"risk_tips"`
	VerifyInfo    struct {
		VerifyMessage string `json:"verify_message"`
	} `json:"verify_info"`
}

type RawMember struct {
	Timestamp   int64  `json:"timestamp"`
	GroupOpenID string `json:"group_openid"`
	MemberID    string `json:"member_openid"`
	UserID      string `json:"user_openid"`
}

type RawInteraction struct {
	ID                string `json:"id"`
	Type              int    `json:"type"`
	Scene             string `json:"scene"`
	ChatType          int    `json:"chat_type"`
	Timestamp         string `json:"timestamp"`
	GroupOpenID       string `json:"group_openid"`
	GroupMemberOpenID string `json:"group_member_openid"`
	UserOpenID        string `json:"user_openid"`
	Data              struct {
		Resolved struct {
			ButtonID   string `json:"button_id"`
			ButtonData string `json:"button_data"`
		} `json:"resolved"`
	} `json:"data"`
}

func MessageEvent(eventType string, payload wire.Payload) (Message, error) {
	var raw RawMessage
	if err := json.Unmarshal(payload.D, &raw); err != nil {
		return Message{}, err
	}
	if strings.HasPrefix(eventType, "GROUP_") && raw.GroupOpenID == "" {
		return Message{}, fmt.Errorf("message event %s has no group ID", eventType)
	}
	if eventType == "C2C_MESSAGE_CREATE" && raw.Author.UserOpenID == "" {
		return Message{}, fmt.Errorf("message event %s has no user ID", eventType)
	}
	return Message{ID: raw.ID, MessageSeq: raw.MsgSeq, Content: raw.Content, Author: user(raw.Author), GroupOpenID: raw.GroupOpenID, UserOpenID: raw.Author.UserOpenID, Timestamp: parseTime(raw.Timestamp), MessageType: raw.MessageType, Scene: scene(raw.Scene), Mentions: users(raw.Mentions), Attachments: attachments(raw.Attachments)}, nil
}

func JoinRequest(payload wire.Payload) (Join, error) {
	var raw RawJoinRequest
	if err := json.Unmarshal(payload.D, &raw); err != nil {
		return Join{}, err
	}
	return Join{GroupID: raw.GroupOpenID, JoinRequestID: raw.JoinRequestID, MemberID: raw.MemberOpenID, Username: raw.Username, ApplyAt: parseTime(raw.ApplyAt), ApplySource: raw.ApplySource, InvitedBy: raw.InvitedBy, VerifyMessage: raw.VerifyInfo.VerifyMessage, RiskTips: raw.RiskTips}, nil
}

func MemberEvent(payload wire.Payload) (Member, error) {
	var raw RawMember
	if err := json.Unmarshal(payload.D, &raw); err != nil {
		return Member{}, err
	}
	return Member{GroupID: raw.GroupOpenID, MemberID: raw.MemberID, UserID: raw.UserID, At: time.Unix(raw.Timestamp, 0)}, nil
}

func InteractionEvent(payload wire.Payload) (Interaction, error) {
	var raw RawInteraction
	if err := json.Unmarshal(payload.D, &raw); err != nil {
		return Interaction{}, err
	}
	return Interaction{ID: raw.ID, Type: raw.Type, Scene: raw.Scene, ChatType: raw.ChatType, GroupID: raw.GroupOpenID, MemberID: raw.GroupMemberOpenID, UserID: raw.UserOpenID, Timestamp: parseTime(raw.Timestamp), ButtonID: raw.Data.Resolved.ButtonID, ButtonData: raw.Data.Resolved.ButtonData}, nil
}

func user(value RawUser) User {
	return User{ID: value.ID, Username: value.Username, Bot: value.Bot, UserOpenID: value.UserOpenID, MemberOpenID: value.MemberOpenID, MemberRole: value.MemberRole}
}
func users(values []RawUser) []User {
	result := make([]User, 0, len(values))
	for _, value := range values {
		result = append(result, user(value))
	}
	return result
}
func attachments(values []RawAttachment) []Attachment {
	result := make([]Attachment, 0, len(values))
	for _, value := range values {
		result = append(result, Attachment{URL: value.URL, Filename: value.Filename, ContentType: value.ContentType, Width: value.Width, Height: value.Height, Size: value.Size})
	}
	return result
}
func scene(value RawScene) Scene {
	result := Scene{Source: value.Source, Ext: make(map[string]string)}
	for _, item := range value.Ext {
		key, val, ok := strings.Cut(item, "=")
		if ok {
			result.Ext[key] = val
		}
	}
	return result
}
func parseTime(value string) time.Time {
	parsed, _ := time.Parse(time.RFC3339, value)
	if parsed.IsZero() {
		if unix, err := strconv.ParseInt(value, 10, 64); err == nil {
			return time.Unix(unix, 0)
		}
	}
	return parsed
}
