package votemute

import (
	"time"

	"dian_go/pkg/qqbot"
)

type vote struct {
	id         string
	groupID    qqbot.GroupID
	targetID   qqbot.MemberID
	targetName string
	deadline   time.Time
	duration   time.Duration
	voters     map[string]bool
}
