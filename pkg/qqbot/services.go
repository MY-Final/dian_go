package qqbot

import (
	"context"
	"time"
)

type MuteStatus struct {
	GlobalMode string
	Members    []MutedMember
}

type MutedMember struct {
	MemberID string
	Username string
	ExpireAt string
}

type JoinRequest struct {
	GroupID       string
	JoinRequestID string
	MemberID      string
	Username      string
	ApplyAt       string
	ApplySource   string
	InvitedBy     string
	VerifyMessage string
	RiskTips      string
}

type JoinRequestQuery struct {
	GroupID string
	Page    string
	Limit   int
}

type GroupService interface {
	Mute(context.Context, GroupID, MemberID, time.Time) error
	Unmute(context.Context, GroupID, MemberID) error
	GetMuteStatus(context.Context, GroupID) (MuteStatus, error)
}

type JoinApprovalService interface {
	List(context.Context, JoinRequestQuery) ([]JoinRequest, error)
	Approve(context.Context, JoinRequest) error
	Decline(context.Context, JoinRequest, string, bool) error
}

type InteractionResponseCode int

const (
	InteractionOK          InteractionResponseCode = 0
	InteractionFailed      InteractionResponseCode = 1
	InteractionRateLimited InteractionResponseCode = 2
	InteractionDuplicate   InteractionResponseCode = 3
	InteractionForbidden   InteractionResponseCode = 4
	InteractionAdminOnly   InteractionResponseCode = 5
)

type InteractionService interface {
	Respond(context.Context, InteractionEvent, InteractionResponseCode) error
}
