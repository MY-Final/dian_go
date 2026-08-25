package votemute

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"dian_go/pkg/qqbot"
)

type testRegistrar struct {
	handlers       map[qqbot.EventType]qqbot.EventHandler
	messageHandler qqbot.EventHandler
}

func (r *testRegistrar) On(eventType qqbot.EventType, handler qqbot.EventHandler) {
	if r.handlers == nil {
		r.handlers = make(map[qqbot.EventType]qqbot.EventHandler)
	}
	r.handlers[eventType] = handler
}
func (r *testRegistrar) OnMessage(handler qqbot.EventHandler) { r.messageHandler = handler }

type testMessages struct {
	replies []qqbot.OutgoingMessage
	sends   []qqbot.OutgoingMessage
}

func (m *testMessages) Send(_ context.Context, _ qqbot.Target, message qqbot.OutgoingMessage) (*qqbot.SentMessage, error) {
	// The test service keeps active notifications so button payloads can be exercised.
	m.sends = append(m.sends, message)
	return &qqbot.SentMessage{}, nil
}
func (m *testMessages) Reply(_ context.Context, _ qqbot.MessageEvent, message qqbot.OutgoingMessage) (*qqbot.SentMessage, error) {
	m.replies = append(m.replies, message)
	return &qqbot.SentMessage{}, nil
}

type testGroups struct {
	mutes      []muteCall
	unmutes    []muteCall
	muteErr    error
	unmuteErr  error
	muteStatus qqbot.MuteStatus
	statusErr  error
}

type muteCall struct {
	groupID  qqbot.GroupID
	memberID qqbot.MemberID
}

func (g *testGroups) Mute(_ context.Context, groupID qqbot.GroupID, memberID qqbot.MemberID, _ time.Time) error {
	g.mutes = append(g.mutes, muteCall{groupID: groupID, memberID: memberID})
	return g.muteErr
}
func (g *testGroups) Unmute(_ context.Context, groupID qqbot.GroupID, memberID qqbot.MemberID) error {
	g.unmutes = append(g.unmutes, muteCall{groupID: groupID, memberID: memberID})
	return g.unmuteErr
}
func (g *testGroups) GetMuteStatus(context.Context, qqbot.GroupID) (qqbot.MuteStatus, error) {
	return g.muteStatus, g.statusErr
}

type testInteractions struct {
	codes []qqbot.InteractionResponseCode
}

type testVoteRepository struct {
	mu    sync.Mutex
	state VoteState
}

func (r *testVoteRepository) Load(context.Context) (VoteState, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return cloneVoteState(r.state), nil
}

func (r *testVoteRepository) Save(_ context.Context, state VoteState) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.state = cloneVoteState(state)
	return nil
}

func cloneVoteState(state VoteState) VoteState {
	copy := VoteState{Sequence: state.Sequence, Votes: make([]VoteRecord, 0, len(state.Votes))}
	for _, record := range state.Votes {
		record.Voters = cloneVotes(record.Voters)
		copy.Votes = append(copy.Votes, record)
	}
	return copy
}

func (i *testInteractions) Respond(_ context.Context, _ qqbot.InteractionEvent, code qqbot.InteractionResponseCode) error {
	i.codes = append(i.codes, code)
	return nil
}

func newTestPlugin() (*Plugin, *testRegistrar, *testMessages, *testGroups) {
	plugin := NewWithRepository(&testVoteRepository{})
	registrar := &testRegistrar{}
	messages := &testMessages{}
	groups := &testGroups{}
	if err := plugin.Setup(qqbot.PluginContext{Events: registrar, Messages: messages, Groups: groups, Interactions: &testInteractions{}}); err != nil {
		panic(err)
	}
	return plugin, registrar, messages, groups
}

func commandContext(messages *testMessages, role string, bot bool) *qqbot.Context {
	return &qqbot.Context{Messages: messages, Message: &qqbot.MessageEvent{
		Content:      "投票禁言",
		Author:       qqbot.User{MemberOpenID: "voter-1"},
		Conversation: qqbot.Conversation{Type: qqbot.ConversationGroup, ID: "group"},
		Mentions:     []qqbot.User{{Username: "target", MemberOpenID: "target", MemberRole: role, Bot: bot}},
	}}
}

func invokeCommand(t *testing.T, registrar *testRegistrar, messages *testMessages, role string, bot bool) {
	t.Helper()
	if registrar.messageHandler == nil {
		t.Fatal("message handler was not registered")
	}
	if err := registrar.messageHandler(context.Background(), commandContext(messages, role, bot)); err != nil {
		t.Fatal(err)
	}
}

func TestVoteMuteNeedsThreeUniqueYesVotesAndMutesOnce(t *testing.T) {
	plugin, registrar, messages, groups := newTestPlugin()
	invokeCommand(t, registrar, messages, "member", false)
	if len(messages.replies) != 1 || messages.replies[0].Keyboard == nil {
		t.Fatalf("vote message = %#v", messages.replies)
	}
	data := messages.replies[0].Keyboard.Content.Rows[0].Buttons[0].Action.Data
	handler := registrar.handlers[qqbot.EventInteraction]
	for _, member := range []string{"voter-2", "voter-3"} {
		ctx := &qqbot.Context{Messages: messages, Groups: groups, Interaction: &qqbot.InteractionEvent{Type: 11, GroupID: "group", MemberID: member, ButtonData: data}, Interactions: &testInteractions{}}
		if err := handler(context.Background(), ctx); err != nil {
			t.Fatal(err)
		}
	}
	plugin.waitAsync()
	if len(groups.mutes) != 1 || groups.mutes[0].memberID != "target" {
		t.Fatalf("mutes = %#v", groups.mutes)
	}
	if len(messages.sends) == 0 {
		t.Fatalf("mute result did not contain unmute button: %#v", messages.sends)
	}
	var button qqbot.KeyboardButton
	found := false
	for _, message := range messages.sends {
		if message.Keyboard == nil || len(message.Keyboard.Content.Rows) == 0 || len(message.Keyboard.Content.Rows[0].Buttons) == 0 {
			continue
		}
		candidate := message.Keyboard.Content.Rows[0].Buttons[0]
		if candidate.Action.Permission.Type == 1 && strings.HasPrefix(candidate.Action.Data, "votemute:v1:unmute:") {
			button = candidate
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("mute result did not contain unmute button: %#v", messages.sends)
	}
	if button.Action.Permission.Type != 1 || !strings.HasPrefix(button.Action.Data, "votemute:v1:unmute:") {
		t.Fatalf("unmute button = %#v", button)
	}
	if err := handler(context.Background(), &qqbot.Context{Messages: messages, Groups: groups, Interaction: &qqbot.InteractionEvent{Type: 11, GroupID: "group", MemberID: "admin", ButtonData: button.Action.Data}, Interactions: &testInteractions{}}); err != nil {
		t.Fatal(err)
	}
	plugin.waitAsync()
	if len(groups.unmutes) != 1 || groups.unmutes[0].memberID != "target" {
		t.Fatalf("unmutes = %#v", groups.unmutes)
	}
	if plugin == nil {
		t.Fatal("plugin unexpectedly nil")
	}
}

func TestVoteMuteRejectsProtectedTargetsAndDuplicateVotes(t *testing.T) {
	for _, test := range []struct {
		name string
		role string
		bot  bool
	}{
		{name: "admin", role: "admin"},
		{name: "owner", role: "owner"},
		{name: "unknown", role: ""},
		{name: "bot", role: "member", bot: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, registrar, messages, _ := newTestPlugin()
			invokeCommand(t, registrar, messages, test.role, test.bot)
			if len(messages.replies) != 1 || messages.replies[0].Keyboard != nil {
				t.Fatalf("protected target message = %#v", messages.replies)
			}
		})
	}

	plugin, registrar, messages, groups := newTestPlugin()
	invokeCommand(t, registrar, messages, "member", false)
	data := messages.replies[0].Keyboard.Content.Rows[0].Buttons[0].Action.Data
	responses := &testInteractions{}
	interaction := &qqbot.Context{Messages: messages, Groups: groups, Interaction: &qqbot.InteractionEvent{Type: 11, GroupID: "group", MemberID: "voter-2", ButtonData: data}, Interactions: responses}
	if err := registrar.handlers[qqbot.EventInteraction](context.Background(), interaction); err != nil {
		t.Fatal(err)
	}
	plugin.waitAsync()
	if err := registrar.handlers[qqbot.EventInteraction](context.Background(), interaction); err != nil {
		t.Fatal(err)
	}
	if len(responses.codes) != 2 || responses.codes[1] != qqbot.InteractionDuplicate {
		t.Fatalf("interaction responses = %#v", responses.codes)
	}
	plugin.waitAsync()
}

func TestVoteMuteReportsMuteFailure(t *testing.T) {
	plugin, registrar, messages, groups := newTestPlugin()
	groups.muteErr = errors.New("permission denied")
	invokeCommand(t, registrar, messages, "member", false)
	data := messages.replies[0].Keyboard.Content.Rows[0].Buttons[0].Action.Data
	for _, member := range []string{"voter-2", "voter-3"} {
		if err := registrar.handlers[qqbot.EventInteraction](context.Background(), &qqbot.Context{Messages: messages, Groups: groups, Interaction: &qqbot.InteractionEvent{Type: 11, GroupID: "group", MemberID: member, ButtonData: data}, Interactions: &testInteractions{}}); err != nil {
			t.Fatal(err)
		}
	}
	plugin.waitAsync()
	if len(groups.mutes) != 1 {
		t.Fatalf("mutes = %#v", groups.mutes)
	}
	if len(plugin.votes) != 1 {
		t.Fatalf("failed mute should keep vote for retry, votes = %#v", plugin.votes)
	}
}

func TestVoteMuteUsesUnifiedMessageStreamForFullGroupMode(t *testing.T) {
	_, registrar, messages, _ := newTestPlugin()
	if registrar.messageHandler == nil {
		t.Fatal("message handler was not registered")
	}
	message := commandContext(messages, "member", false)
	message.Event.Type = qqbot.EventGroupMessage
	if err := registrar.messageHandler(context.Background(), message); err != nil {
		t.Fatal(err)
	}
	if len(messages.replies) != 1 || messages.replies[0].Keyboard == nil {
		t.Fatalf("full group message did not create vote: %#v", messages.replies)
	}
}

func TestParseDuration(t *testing.T) {
	if duration, err := parseDuration("投票禁言", "投票禁言", 10*time.Minute); err != nil || duration != 10*time.Minute {
		t.Fatalf("default duration = %s, err = %v", duration, err)
	}
	if duration, err := parseDuration("投票禁言 10", "投票禁言", time.Minute); err != nil || duration != 10*time.Minute {
		t.Fatalf("numeric duration = %s, err = %v", duration, err)
	}
	if duration, err := parseDuration("投票禁言 1d", "投票禁言", time.Minute); err != nil || duration != 24*time.Hour {
		t.Fatalf("duration = %s, err = %v", duration, err)
	}
	if _, err := parseDuration("投票禁言 31d", "投票禁言", time.Minute); err == nil {
		t.Fatal("duration over 30 days was accepted")
	}
}
