package votemute

import (
	"time"

	"dian_go/pkg/qqbot"
)

type vote struct {
	id           string
	groupID      qqbot.GroupID
	targetID     qqbot.MemberID
	targetName   string
	initiatorID  string
	createdAt    time.Time
	deadline     time.Time
	duration     time.Duration
	status       VoteStatus
	lastError    string
	muteApplied  bool
	voters       map[string]VoteChoice
	participants map[string]bool
}
