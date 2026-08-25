package votemute

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dian_go/pkg/qqbot"
)

func TestJSONVoteStateSurvivesPluginRecreation(t *testing.T) {
	dataDir := t.TempDir()
	first := NewWithDataDir(dataDir)
	firstRegistrar := &testRegistrar{}
	firstMessages := &testMessages{}
	firstGroups := &testGroups{}
	if err := first.Setup(qqbot.PluginContext{Events: firstRegistrar, Messages: firstMessages, Groups: firstGroups, Interactions: &testInteractions{}}); err != nil {
		t.Fatal(err)
	}
	if err := firstRegistrar.messageHandler(context.Background(), commandContext(firstMessages, "member", false)); err != nil {
		t.Fatal(err)
	}
	statePath := filepath.Join(dataDir, "votemute", "votes.json")
	if _, err := os.Stat(statePath); err != nil {
		t.Fatalf("state file was not created: %v", err)
	}

	second := NewWithDataDir(dataDir)
	secondRegistrar := &testRegistrar{}
	if err := second.Setup(qqbot.PluginContext{Events: secondRegistrar, Messages: &testMessages{}, Groups: &testGroups{}, Interactions: &testInteractions{}}); err != nil {
		t.Fatal(err)
	}
	second.mu.Lock()
	defer second.mu.Unlock()
	if len(second.votes) != 1 {
		t.Fatalf("restored votes = %d, want 1", len(second.votes))
	}
	for _, current := range second.votes {
		if current.targetID != "target" || current.duration <= 0 || current.status != VoteStatusActive || current.initiatorID != "voter-1" || len(current.voters) != 0 {
			t.Fatalf("restored vote = %#v", current)
		}
	}
}

func TestSettlingVoteResumesAfterPluginRecreation(t *testing.T) {
	repository := &testVoteRepository{state: VoteState{Sequence: 1, Votes: []VoteRecord{{
		ID: "1", GroupID: "group", TargetID: "target", TargetName: "target", InitiatorID: "voter-1",
		CreatedAt: time.Now().Add(-time.Minute), Deadline: time.Now().Add(-time.Second), Duration: time.Minute,
		Status: VoteStatusSettling, Voters: map[string]VoteChoice{"voter-1": VoteChoiceYes, "voter-2": VoteChoiceYes, "voter-3": VoteChoiceYes},
	}}}}
	plugin := NewWithRepository(repository)
	registrar := &testRegistrar{}
	groups := &testGroups{}
	if err := plugin.Setup(qqbot.PluginContext{Events: registrar, Messages: &testMessages{}, Groups: groups, Interactions: &testInteractions{}}); err != nil {
		t.Fatal(err)
	}
	plugin.waitAsync()
	if len(groups.mutes) != 1 || len(plugin.votes) != 0 {
		t.Fatalf("settling vote was not resumed: mutes=%#v votes=%#v", groups.mutes, plugin.votes)
	}
}
