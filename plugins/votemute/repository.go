package votemute

import (
	"context"
	"time"
)

// VoteRepository persists vote state independently from the vote workflow.
// The JSON implementation is the default; a database adapter can implement
// this interface later without changing the plugin's command or event code.
type VoteRepository interface {
	Load(context.Context) (VoteState, error)
	Save(context.Context, VoteState) error
}

// VoteState is the durable state required to restore active votes.
type VoteState struct {
	Sequence uint64
	Votes    []VoteRecord
}

// VoteRecord is the serializable form of an active vote.
type VoteRecord struct {
	ID         string
	GroupID    string
	TargetID   string
	TargetName string
	Deadline   time.Time
	Duration   time.Duration
	Voters     map[string]bool
}
