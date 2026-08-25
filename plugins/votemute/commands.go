package votemute

import (
	"context"
	"strings"
	"time"

	"dian_go/pkg/qqbot"
)

func (p *Plugin) handleCommand(callContext context.Context, eventContext *qqbot.Context) error {
	message := eventContext.Message
	if message == nil || message.Conversation.Type != qqbot.ConversationGroup {
		return nil
	}
	content := strings.TrimSpace(message.Content)
	switch content {
	case "禁言插件", "禁言菜单", "禁言面板", "禁言规则", "进行中投票", "禁言列表":
		return p.replyView(callContext, eventContext, content)
	}
	const command = "投票禁言"
	if !strings.HasPrefix(content, command) {
		return nil
	}
	if len(message.Mentions) == 0 && strings.TrimSpace(strings.TrimPrefix(content, command)) == "" {
		return p.replyPanel(callContext, eventContext)
	}
	if len(message.Mentions) != 1 {
		return p.replyText(callContext, eventContext, "用法：投票禁言 @成员 [分钟]；不填时长默认 10 分钟。")
	}
	return p.startVote(callContext, eventContext, message, command)
}

func (p *Plugin) replyView(ctx context.Context, eventContext *qqbot.Context, command string) error {
	switch command {
	case "禁言插件", "禁言菜单", "禁言面板":
		return p.replyMessage(ctx, eventContext, p.panelMessage())
	case "禁言规则":
		return p.replyMessage(ctx, eventContext, p.rulesMessage())
	case "进行中投票":
		return p.replyMessage(ctx, eventContext, p.activeVotesMessage(eventContext.Message.Conversation.ID))
	case "禁言列表":
		return p.replyMuteList(ctx, eventContext, 0, true)
	default:
		return nil
	}
}

func (p *Plugin) replyPanel(ctx context.Context, eventContext *qqbot.Context) error {
	return p.replyMessage(ctx, eventContext, p.panelMessage())
}

func (p *Plugin) replyMessage(ctx context.Context, eventContext *qqbot.Context, message qqbot.OutgoingMessage) error {
	_, err := eventContext.Reply(ctx, message)
	return err
}

func (p *Plugin) replyText(ctx context.Context, eventContext *qqbot.Context, text string) error {
	return p.replyMessage(ctx, eventContext, qqbot.Text(text))
}

func (p *Plugin) startVote(ctx context.Context, eventContext *qqbot.Context, message *qqbot.MessageEvent, command string) error {
	target := message.Mentions[0]
	if target.Bot || target.MemberOpenID == "" || !isNormalMember(target.MemberRole) {
		return p.replyText(ctx, eventContext, "投票禁言只允许针对已确认的普通成员，不能禁言管理员、群主或机器人。")
	}
	initiatorID := memberID(message.Author)
	if initiatorID == "" {
		return p.replyText(ctx, eventContext, "无法识别发起人的群成员身份，投票未创建。")
	}
	if initiatorID == target.MemberOpenID {
		return p.replyText(ctx, eventContext, "不能发起针对自己的禁言投票。")
	}
	if p.groups == nil {
		return p.replyText(ctx, eventContext, "群服务未配置，投票未创建。")
	}
	status, err := p.groups.GetMuteStatus(ctx, qqbot.GroupID(message.Conversation.ID))
	if err != nil {
		return p.replyText(ctx, eventContext, "无法确认目标当前是否被禁言，投票未创建，请稍后重试。")
	}
	for _, member := range status.Members {
		if member.MemberID == target.MemberOpenID {
			return p.replyText(ctx, eventContext, "这个成员当前已经被禁言，不能重复发起投票。")
		}
	}
	config := p.configSnapshot()
	duration, err := parseDuration(message.Content, command, config.MuteDuration)
	if err != nil {
		return p.replyText(ctx, eventContext, "时长格式无效，请填写分钟数，例如 10；最长 30 天。")
	}

	groupID := qqbot.GroupID(message.Conversation.ID)
	key := voteKey(groupID, target.MemberOpenID)
	p.mu.Lock()
	previous := p.votes[key]
	if existing := previous; existing != nil && (existing.status == VoteStatusSettling || time.Now().Before(existing.deadline)) {
		p.mu.Unlock()
		return p.replyText(ctx, eventContext, "这个成员已经有进行中的投票，请直接点击已有投票按钮。")
	}
	if previous != nil {
		p.mu.Unlock()
		p.claimExpiredVotes()
		return p.replyText(ctx, eventContext, "这个成员的投票刚刚到期，正在结算，请稍后再发起。")
	}
	now := time.Now()
	current := &vote{id: p.nextID(), groupID: groupID, targetID: qqbot.MemberID(target.MemberOpenID), targetName: displayName(target), initiatorID: initiatorID, createdAt: now, deadline: now.Add(config.VoteWindow), duration: duration, status: VoteStatusActive, voters: make(map[string]VoteChoice), participants: make(map[string]bool)}
	p.votes[key] = current
	if err := p.saveStateLocked(ctx); err != nil {
		if previous == nil {
			delete(p.votes, key)
		} else {
			p.votes[key] = previous
		}
		p.mu.Unlock()
		return p.replyText(ctx, eventContext, "投票状态保存失败，投票未创建，请稍后重试。")
	}
	p.mu.Unlock()
	return p.replyMessage(ctx, eventContext, p.voteMessage(current, config.Threshold))
}

func voteKey(groupID qqbot.GroupID, memberID string) string {
	return string(groupID) + "\x00" + memberID
}

func memberID(user qqbot.User) string {
	if user.MemberOpenID != "" {
		return user.MemberOpenID
	}
	if user.UserOpenID != "" {
		return user.UserOpenID
	}
	return user.ID
}

func displayName(user qqbot.User) string {
	if user.Username != "" {
		return user.Username
	}
	if user.MemberOpenID == "" && user.UserOpenID != "" {
		return user.UserOpenID
	}
	return user.MemberOpenID
}

func isNormalMember(role string) bool { return strings.EqualFold(strings.TrimSpace(role), "member") }
