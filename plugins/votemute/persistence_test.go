package votemute

import (
	"context"
	"os"
	"path/filepath"
	"testing"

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
		if current.targetID != "target" || current.duration <= 0 || len(current.voters) != 1 {
			t.Fatalf("restored vote = %#v", current)
		}
	}
}
