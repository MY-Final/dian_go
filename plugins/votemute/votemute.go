package votemute

import (
	"context"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"dian_go/pkg/qqbot"
)

const (
	defaultThreshold    = 3
	defaultVoteWindow   = 5 * time.Minute
	defaultMuteDuration = 10 * time.Minute
	maxMuteDuration     = 30 * 24 * time.Hour
)

type Config struct {
	Threshold    int
	VoteWindow   time.Duration
	MuteDuration time.Duration
}

type Plugin struct {
	mu       sync.Mutex
	config   Config
	sequence uint64
	votes    map[string]*vote
	messages qqbot.MessageService
	groups   qqbot.GroupService
}

type vote struct {
	id         string
	groupID    qqbot.GroupID
	targetID   qqbot.MemberID
	targetName string
	deadline   time.Time
	duration   time.Duration
	voters     map[string]bool
}

func New() *Plugin {
	return &Plugin{
		config: Config{Threshold: defaultThreshold, VoteWindow: defaultVoteWindow, MuteDuration: defaultMuteDuration},
		votes:  make(map[string]*vote),
	}
}

func (p *Plugin) Name() string { return "votemute" }

func (p *Plugin) RequiredIntents() uint64 { return qqbot.IntentInteraction }

func (p *Plugin) Setup(ctx qqbot.PluginContext) error {
	p.mu.Lock()
	p.config = loadConfig(ctx.Config)
	p.messages = ctx.Messages
	p.groups = ctx.Groups
	if p.votes == nil {
		p.votes = make(map[string]*vote)
	}
	p.mu.Unlock()

	ctx.Events.OnMessage(p.handleCommand)
	ctx.Events.On(qqbot.EventInteraction, p.handleInteraction)
	return nil
}

func (p *Plugin) Close(context.Context) error { return nil }

func (p *Plugin) handleCommand(callContext context.Context, eventContext *qqbot.Context) error {
	message := eventContext.Message
	if message == nil || message.Conversation.Type != qqbot.ConversationGroup {
		return nil
	}
	const command = "投票禁言"
	content := strings.TrimSpace(message.Content)
	if !strings.HasPrefix(content, command) {
		return nil
	}

	if len(message.Mentions) != 1 {
		return p.replyText(callContext, eventContext, "用法：投票禁言 @成员 [时长，例如 10m]")
	}
	target := message.Mentions[0]
	if target.Bot || target.MemberOpenID == "" || !isNormalMember(target.MemberRole) {
		return p.replyText(callContext, eventContext, "投票禁言只允许针对已确认的普通成员，不能禁言管理员、群主或机器人。")
	}
	voterID := memberID(message.Author)
	if voterID == "" {
		return p.replyText(callContext, eventContext, "无法识别发起人的群成员身份，投票未创建。")
	}
	if voterID == target.MemberOpenID {
		return p.replyText(callContext, eventContext, "不能发起针对自己的禁言投票。")
	}
	duration, err := parseDuration(content, command, p.config.MuteDuration)
	if err != nil {
		return p.replyText(callContext, eventContext, "时长格式无效，请填写分钟数，例如 10；最长 30 天。")
	}

	groupID := qqbot.GroupID(message.Conversation.ID)
	key := string(groupID) + "\x00" + target.MemberOpenID
	p.mu.Lock()
	if existing := p.votes[key]; existing != nil && time.Now().Before(existing.deadline) {
		p.mu.Unlock()
		return p.replyText(callContext, eventContext, "这个成员已经有进行中的投票，请直接点击已有投票按钮。")
	}
	voteID := strconv.FormatUint(atomic.AddUint64(&p.sequence, 1), 10)
	current := &vote{id: voteID, groupID: groupID, targetID: qqbot.MemberID(target.MemberOpenID), targetName: displayName(target), deadline: time.Now().Add(p.config.VoteWindow), duration: duration, voters: map[string]bool{voterID: true}}
	p.votes[key] = current
	config := p.config
	p.mu.Unlock()

	_, err = eventContext.Reply(callContext, p.voteMessage(current, config.Threshold))
	return err
}

func (p *Plugin) handleInteraction(callContext context.Context, eventContext *qqbot.Context) error {
	interaction := eventContext.Interaction
	if interaction == nil || interaction.Type != 11 || !strings.HasPrefix(interaction.ButtonData, "votemute:") {
		return nil
	}
	if strings.HasPrefix(interaction.ButtonData, "votemute:unmute:") {
		return p.handleUnmute(callContext, eventContext)
	}
	parts := strings.Split(interaction.ButtonData, ":")
	if len(parts) != 3 || (parts[2] != "yes" && parts[2] != "no") {
		return eventContext.Respond(callContext, qqbot.InteractionFailed)
	}
	voterID := interaction.MemberID
	if voterID == "" {
		voterID = interaction.UserID
	}
	if voterID == "" || interaction.GroupID == "" {
		return eventContext.Respond(callContext, qqbot.InteractionFailed)
	}
	p.mu.Lock()
	key, current := p.findVoteLocked(interaction.GroupID, parts[1])
	if current == nil || time.Now().After(current.deadline) {
		if key != "" {
			delete(p.votes, key)
		}
		p.mu.Unlock()
		return eventContext.Respond(callContext, qqbot.InteractionDuplicate)
	}
	if _, exists := current.voters[voterID]; exists && current.voters[voterID] == (parts[2] == "yes") {
		p.mu.Unlock()
		return eventContext.Respond(callContext, qqbot.InteractionDuplicate)
	}
	current.voters[voterID] = parts[2] == "yes"
	yesCount := countYes(current.voters)
	config := p.config
	completed := yesCount >= config.Threshold
	if completed {
		delete(p.votes, key)
	}
	snapshot := *current
	snapshot.voters = cloneVotes(current.voters)
	p.mu.Unlock()

	if err := eventContext.Respond(callContext, qqbot.InteractionOK); err != nil {
		return err
	}
	if completed {
		err := p.groups.Mute(callContext, snapshot.groupID, snapshot.targetID, time.Now().Add(snapshot.duration))
		if err != nil {
			return p.sendStatus(callContext, snapshot.groupID, fmt.Sprintf("禁言投票已达到 %d 票，但执行禁言失败：%v", config.Threshold, err))
		}
		return p.sendMuteSuccess(callContext, snapshot)
	}
	_, err := p.messages.Send(callContext, qqbot.Target{Type: qqbot.ConversationGroup, ID: snapshot.groupIDString()}, p.voteMessage(&snapshot, config.Threshold))
	return err
}

func (p *Plugin) handleUnmute(callContext context.Context, eventContext *qqbot.Context) error {
	interaction := eventContext.Interaction
	encoded := strings.TrimPrefix(interaction.ButtonData, "votemute:unmute:")
	memberID, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil || len(memberID) == 0 || interaction.GroupID == "" {
		return eventContext.Respond(callContext, qqbot.InteractionFailed)
	}
	if err := eventContext.Respond(callContext, qqbot.InteractionOK); err != nil {
		return err
	}
	groupID := qqbot.GroupID(interaction.GroupID)
	if err := p.groups.Unmute(callContext, groupID, qqbot.MemberID(memberID)); err != nil {
		return p.sendStatus(callContext, groupID, fmt.Sprintf("解除禁言失败：%v", err))
	}
	return p.sendStatus(callContext, groupID, "已解除禁言。")
}

func (p *Plugin) findVoteLocked(groupID, voteID string) (string, *vote) {
	for key, current := range p.votes {
		if string(current.groupID) == groupID && current.id == voteID {
			return key, current
		}
	}
	return "", nil
}

func (p *Plugin) replyText(ctx context.Context, eventContext *qqbot.Context, text string) error {
	_, err := eventContext.Reply(ctx, qqbot.Text(text))
	return err
}

func (p *Plugin) sendStatus(ctx context.Context, groupID qqbot.GroupID, text string) error {
	_, err := p.messages.Send(ctx, qqbot.Target{Type: qqbot.ConversationGroup, ID: string(groupID)}, qqbot.Text(text))
	return err
}

func (p *Plugin) sendMuteSuccess(ctx context.Context, current vote) error {
	message := qqbot.OutgoingMessage{
		Text: fmt.Sprintf("禁言投票通过：%s 已被禁言 %s。", current.targetName, formatDuration(current.duration)),
		Keyboard: &qqbot.Keyboard{Content: &qqbot.KeyboardContent{Rows: []qqbot.KeyboardRow{{Buttons: []qqbot.KeyboardButton{{
			ID:         "votemute-unmute-" + current.id,
			RenderData: qqbot.ButtonRender{Label: "解除禁言", VisitedLabel: "已解除禁言", Style: 1},
			Action:     qqbot.ButtonAction{Type: 1, Permission: qqbot.ButtonPermission{Type: 1}, Data: unmuteData(current.targetID)},
		}}}}}},
	}
	_, err := p.messages.Send(ctx, qqbot.Target{Type: qqbot.ConversationGroup, ID: string(current.groupID)}, message)
	return err
}

func unmuteData(memberID qqbot.MemberID) string {
	return "votemute:unmute:" + base64.RawURLEncoding.EncodeToString([]byte(memberID))
}

func (p *Plugin) voteMessage(current *vote, threshold int) qqbot.OutgoingMessage {
	yesCount := countYes(current.voters)
	return qqbot.OutgoingMessage{
		Markdown: &qqbot.Markdown{Content: fmt.Sprintf("## 禁言投票\n\n目标：**%s**\n\n当前赞成：**%d/%d**\n\n投票截止：**%s**\n\n规则：发起人计 1 票，每人只能计 1 票；管理员、群主和机器人不能作为目标。", current.targetName, yesCount, threshold, current.deadline.Format("15:04:05"))},
		Keyboard: &qqbot.Keyboard{Content: &qqbot.KeyboardContent{Rows: []qqbot.KeyboardRow{{Buttons: []qqbot.KeyboardButton{
			{ID: "votemute-yes-" + current.id, RenderData: qqbot.ButtonRender{Label: "赞成", VisitedLabel: "已投赞成", Style: 1}, Action: qqbot.ButtonAction{Type: 1, Permission: qqbot.ButtonPermission{Type: 2}, Data: "votemute:" + current.id + ":yes"}},
			{ID: "votemute-no-" + current.id, RenderData: qqbot.ButtonRender{Label: "反对", VisitedLabel: "已投反对", Style: 0}, Action: qqbot.ButtonAction{Type: 1, Permission: qqbot.ButtonPermission{Type: 2}, Data: "votemute:" + current.id + ":no"}},
		}}}}},
	}
}

func (v *vote) groupIDString() string { return string(v.groupID) }

func memberID(user qqbot.User) string {
	if user.MemberOpenID != "" {
		return user.MemberOpenID
	}
	return user.ID
}

func displayName(user qqbot.User) string {
	if user.Username != "" {
		return user.Username
	}
	return user.MemberOpenID
}

func isNormalMember(role string) bool { return strings.EqualFold(strings.TrimSpace(role), "member") }

func countYes(voters map[string]bool) int {
	count := 0
	for _, yes := range voters {
		if yes {
			count++
		}
	}
	return count
}

func cloneVotes(voters map[string]bool) map[string]bool {
	copy := make(map[string]bool, len(voters))
	for id, yes := range voters {
		copy[id] = yes
	}
	return copy
}

func parseDuration(content, command string, fallback time.Duration) (time.Duration, error) {
	rest := strings.TrimSpace(strings.TrimPrefix(content, command))
	if rest == "" {
		return fallback, nil
	}
	fields := strings.Fields(rest)
	value := fields[len(fields)-1]
	if strings.HasPrefix(value, "@") {
		return fallback, nil
	}
	if number, err := strconv.ParseInt(value, 10, 64); err == nil {
		if number > int64(maxMuteDuration/time.Minute) {
			return 0, fmt.Errorf("mute duration out of range")
		}
		duration := time.Duration(number) * time.Minute
		return duration, validateDuration(duration)
	}
	if strings.HasSuffix(value, "d") {
		number, err := strconv.ParseFloat(strings.TrimSuffix(value, "d"), 64)
		if err != nil {
			return 0, err
		}
		return time.Duration(number * float64(24*time.Hour)), validateDuration(time.Duration(number * float64(24*time.Hour)))
	}
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, err
	}
	return duration, validateDuration(duration)
}

func validateDuration(duration time.Duration) error {
	if duration <= 0 || duration > maxMuteDuration {
		return fmt.Errorf("mute duration out of range")
	}
	return nil
}

func formatDuration(duration time.Duration) string {
	if duration%(24*time.Hour) == 0 {
		return strconv.Itoa(int(duration/(24*time.Hour))) + "天"
	}
	if duration%time.Hour == 0 {
		return strconv.Itoa(int(duration/time.Hour)) + "小时"
	}
	if duration%time.Minute == 0 {
		return strconv.Itoa(int(duration/time.Minute)) + "分钟"
	}
	return duration.String()
}

func loadConfig(values map[string]any) Config {
	config := Config{Threshold: defaultThreshold, VoteWindow: defaultVoteWindow, MuteDuration: defaultMuteDuration}
	if value, ok := intValue(values["threshold"]); ok && value >= defaultThreshold {
		config.Threshold = value
	}
	if value, ok := durationValue(values["vote_window"]); ok && value > 0 {
		config.VoteWindow = value
	}
	if value, ok := durationValue(values["mute_duration"]); ok && validateDuration(value) == nil {
		config.MuteDuration = value
	}
	return config
}

func intValue(value any) (int, bool) {
	switch value := value.(type) {
	case int:
		return value, true
	case int64:
		return int(value), true
	case float64:
		return int(value), value == float64(int(value))
	case string:
		parsed, err := strconv.Atoi(value)
		return parsed, err == nil
	default:
		return 0, false
	}
}

func durationValue(value any) (time.Duration, bool) {
	text, ok := value.(string)
	if !ok {
		return 0, false
	}
	if strings.HasSuffix(text, "d") {
		number, err := strconv.ParseFloat(strings.TrimSuffix(text, "d"), 64)
		if err != nil {
			return 0, false
		}
		return time.Duration(number * float64(24*time.Hour)), true
	}
	duration, err := time.ParseDuration(text)
	return duration, err == nil
}
