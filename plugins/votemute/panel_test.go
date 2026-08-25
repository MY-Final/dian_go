package votemute

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"dian_go/pkg/qqbot"
)

func TestPanelAndMuteListViews(t *testing.T) {
	_, registrar, messages, groups := newTestPlugin()
	view := commandContext(messages, "", false)
	view.Message.Content = "禁言插件"
	view.Message.Mentions = nil
	if err := registrar.messageHandler(context.Background(), view); err != nil {
		t.Fatal(err)
	}
	if len(messages.replies) != 1 || messages.replies[0].Markdown == nil {
		t.Fatalf("panel = %#v", messages.replies)
	}
	if rows := messages.replies[0].Keyboard.Content.Rows; len(rows) != 3 || len(rows[0].Buttons) != 2 {
		t.Fatalf("panel buttons = %#v", messages.replies[0].Keyboard)
	}

	messages.replies = nil
	groups.muteStatus.Members = make([]qqbot.MutedMember, 11)
	for index := range groups.muteStatus.Members {
		groups.muteStatus.Members[index] = qqbot.MutedMember{MemberID: "member-" + string(rune('a'+index)), Username: "成员" + string(rune('1'+index)), ExpireAt: "invalid"}
	}
	view.Message.Content = "禁言列表"
	if err := registrar.messageHandler(context.Background(), view); err != nil {
		t.Fatal(err)
	}
	if len(messages.replies) != 1 {
		t.Fatalf("mute list replies = %#v", messages.replies)
	}
	rows := messages.replies[0].Keyboard.Content.Rows
	if len(rows) != 12 {
		t.Fatalf("mute list rows = %d, want 12", len(rows))
	}
	if rows[0].Buttons[0].Action.Permission.Type != 1 {
		t.Fatal("unmute buttons must be administrator-only")
	}
	if rows[10].Buttons[0].Action.Data != "votemute:v1:mutes:1" {
		t.Fatalf("next page action = %q", rows[10].Buttons[0].Action.Data)
	}
}

func TestCannotStartVoteForAlreadyMutedTarget(t *testing.T) {
	_, registrar, messages, groups := newTestPlugin()
	groups.muteStatus.Members = []qqbot.MutedMember{{MemberID: "target"}}
	invokeCommand(t, registrar, messages, "member", false)
	if len(messages.replies) != 1 || messages.replies[0].Keyboard != nil || !strings.Contains(messages.replies[0].Text, "已经被禁言") {
		t.Fatalf("already muted target response = %#v", messages.replies)
	}
}

func TestActiveVoteCancelIsAdminOnlyAndGroupScoped(t *testing.T) {
	plugin, registrar, messages, _ := newTestPlugin()
	invokeCommand(t, registrar, messages, "member", false)
	messages.replies = nil
	view := commandContext(messages, "", false)
	view.Message.Content = "进行中投票"
	view.Message.Mentions = nil
	if err := registrar.messageHandler(context.Background(), view); err != nil {
		t.Fatal(err)
	}
	rows := messages.replies[0].Keyboard.Content.Rows
	cancelData := rows[0].Buttons[0].Action.Data
	if rows[0].Buttons[0].Action.Permission.Type != 1 || !strings.HasPrefix(cancelData, "votemute:v1:cancel:") {
		t.Fatalf("cancel button = %#v", rows[0].Buttons[0])
	}
	handler := registrar.handlers[qqbot.EventInteraction]
	response := &testInteractions{}
	if err := handler(context.Background(), &qqbot.Context{Interaction: &qqbot.InteractionEvent{Type: 11, GroupID: "other", MemberID: "admin", ButtonData: cancelData}, Interactions: response}); err != nil {
		t.Fatal(err)
	}
	if response.codes[0] != qqbot.InteractionDuplicate {
		t.Fatalf("cross-group cancel response = %#v", response.codes)
	}
	response = &testInteractions{}
	if err := handler(context.Background(), &qqbot.Context{Interaction: &qqbot.InteractionEvent{Type: 11, GroupID: "group", ButtonData: cancelData}, Interactions: response}); err != nil {
		t.Fatal(err)
	}
	if response.codes[0] != qqbot.InteractionForbidden {
		t.Fatalf("non-member cancel response = %#v", response.codes)
	}
	response = &testInteractions{}
	if err := handler(context.Background(), &qqbot.Context{Messages: messages, Interaction: &qqbot.InteractionEvent{Type: 11, GroupID: "group", MemberID: "admin", ButtonData: cancelData}, Interactions: response}); err != nil {
		t.Fatal(err)
	}
	plugin.waitAsync()
	if response.codes[0] != qqbot.InteractionOK || len(messages.sends) == 0 || !strings.Contains(messages.sends[len(messages.sends)-1].Text, "取消") {
		t.Fatalf("cancel result response=%#v sends=%#v", response.codes, messages.sends)
	}
}

type delayedMessages struct {
	started chan struct{}
	release chan struct{}
}

func (m *delayedMessages) Send(ctx context.Context, _ qqbot.Target, _ qqbot.OutgoingMessage) (*qqbot.SentMessage, error) {
	close(m.started)
	select {
	case <-m.release:
		return &qqbot.SentMessage{}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (m *delayedMessages) Reply(context.Context, qqbot.MessageEvent, qqbot.OutgoingMessage) (*qqbot.SentMessage, error) {
	return &qqbot.SentMessage{}, nil
}

func TestInteractionAcknowledgesBeforeFollowUpSend(t *testing.T) {
	plugin := NewWithRepository(&testVoteRepository{})
	registrar := &testRegistrar{}
	messages := &delayedMessages{started: make(chan struct{}), release: make(chan struct{})}
	if err := plugin.Setup(qqbot.PluginContext{Events: registrar, Messages: messages, Groups: &testGroups{}}); err != nil {
		t.Fatal(err)
	}
	responses := &testInteractions{}
	started := time.Now()
	err := registrar.handlers[qqbot.EventInteraction](context.Background(), &qqbot.Context{
		Interaction:  &qqbot.InteractionEvent{Type: 11, GroupID: "group", ButtonData: action("menu")},
		Interactions: responses,
		Timeout:      time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(responses.codes) != 1 || responses.codes[0] != qqbot.InteractionOK {
		t.Fatalf("acknowledgement = %#v", responses.codes)
	}
	if elapsed := time.Since(started); elapsed > 100*time.Millisecond {
		t.Fatalf("interaction handler waited %s for follow-up send", elapsed)
	}
	select {
	case <-messages.started:
	case <-time.After(time.Second):
		t.Fatal("follow-up send did not start")
	}
	close(messages.release)
	plugin.waitAsync()
}

func TestMuteListAPIErrorIsReported(t *testing.T) {
	_, registrar, messages, groups := newTestPlugin()
	groups.statusErr = errors.New("permission denied")
	view := commandContext(messages, "", false)
	view.Message.Content = "禁言列表"
	view.Message.Mentions = nil
	if err := registrar.messageHandler(context.Background(), view); err != nil {
		t.Fatal(err)
	}
	if len(messages.replies) != 1 || !strings.Contains(messages.replies[0].Text, "permission denied") {
		t.Fatalf("list error = %#v", messages.replies)
	}
}

func TestParseActionRejectsMalformedValues(t *testing.T) {
	for _, value := range []string{"", "votemute", "votemute:v1", "votemute:v2:menu", "votemute:v1:"} {
		if _, _, ok := parseAction(value); ok {
			t.Fatalf("malformed action accepted: %q", value)
		}
	}
	kind, args, ok := parseAction("votemute:v1:vote:42:yes")
	if !ok || kind != "vote" || len(args) != 2 || args[0] != "42" || args[1] != "yes" {
		t.Fatalf("valid action parsed as kind=%q args=%#v ok=%v", kind, args, ok)
	}
}

func TestVoteMessageShowsVoterChoices(t *testing.T) {
	message := (&Plugin{}).voteMessage(&vote{
		targetName:   "目标",
		deadline:     time.Now().Add(time.Minute),
		voters:       map[string]VoteChoice{"member-b": VoteChoiceNo, "member-a": VoteChoiceYes},
		participants: map[string]bool{"member-a": true, "member-b": true, "member-c": true},
	}, 3)
	if message.Markdown == nil {
		t.Fatal("vote message has no markdown")
	}
	content := message.Markdown.Content
	for _, expected := range []string{
		"赞成（1）：<qqbot-at-user id=\"member-a\"/>",
		"反对（1）：<qqbot-at-user id=\"member-b\"/>",
		"弃权/未投票：1",
	} {
		if !strings.Contains(content, expected) {
			t.Fatalf("vote message missing %q: %s", expected, content)
		}
	}
}

func TestInteractionAcknowledgesStaleAndUnsupportedActions(t *testing.T) {
	_, registrar, _, _ := newTestPlugin()
	handler := registrar.handlers[qqbot.EventInteraction]
	for _, interaction := range []qqbot.InteractionEvent{
		{Type: 11, ButtonData: "votemute:v0:mutes:0"},
		{Type: 11, ButtonData: "old-button"},
		{Type: 12, ButtonData: "quick-menu"},
	} {
		responses := &testInteractions{}
		if err := handler(context.Background(), &qqbot.Context{Interaction: &interaction, Interactions: responses}); err != nil {
			t.Fatalf("interaction %#v: %v", interaction, err)
		}
		if len(responses.codes) != 1 || responses.codes[0] != qqbot.InteractionFailed {
			t.Fatalf("interaction %#v response = %#v", interaction, responses.codes)
		}
	}
}
