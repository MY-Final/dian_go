package votemute

import (
	"context"
	"encoding/base64"
	"strconv"
	"time"

	"dian_go/pkg/qqbot"
)

func (p *Plugin) handleInteraction(ctx context.Context, eventContext *qqbot.Context) error {
	interaction := eventContext.Interaction
	if interaction == nil {
		return nil
	}
	// Type 11 is the inline-keyboard callback used by this plugin. Type 12 is
	// also acknowledged by QQ, but this plugin has no quick-menu actions for
	// it. Do not leave a supported interaction loading until the client timeout.
	if interaction.Type == 12 {
		return eventContext.Respond(ctx, qqbot.InteractionFailed)
	}
	if interaction.Type != 11 {
		return nil
	}
	kind, args, ok := parseAction(interaction.ButtonData)
	if !ok {
		// Stale buttons can outlive a plugin update. They still need a terminal
		// response, otherwise QQ reports a request timeout to the user.
		return eventContext.Respond(ctx, qqbot.InteractionFailed)
	}
	switch kind {
	case "vote":
		return p.handleVoteAction(ctx, eventContext, args)
	case "cancel":
		return p.handleCancelAction(ctx, eventContext, args)
	case "retry":
		return p.handleSettlementRetry(ctx, eventContext, args)
	case "settle-cancel":
		return p.handleSettlementCancel(ctx, eventContext, args)
	case "unmute":
		return p.handleUnmute(ctx, eventContext, args)
	case "menu":
		return p.respondAndSend(ctx, eventContext, p.panelMessage())
	case "rules":
		return p.respondAndSend(ctx, eventContext, p.rulesMessage())
	case "votes":
		if err := eventContext.Respond(ctx, qqbot.InteractionOK); err != nil {
			return err
		}
		groupID := qqbot.GroupID(interaction.GroupID)
		p.runAsync(eventContext, func(workContext context.Context) error {
			return p.sendGroup(workContext, groupID, p.activeVotesMessage(string(groupID)))
		})
		return nil
	case "start":
		if err := eventContext.Respond(ctx, qqbot.InteractionOK); err != nil {
			return err
		}
		groupID := qqbot.GroupID(interaction.GroupID)
		p.runAsync(eventContext, func(workContext context.Context) error {
			return p.sendGroup(workContext, groupID, qqbot.Text("请发送：投票禁言 @成员 [分钟]；不填时长默认 10 分钟。"))
		})
		return nil
	case "mutes":
		return p.handleMuteListAction(ctx, eventContext, args)
	default:
		return eventContext.Respond(ctx, qqbot.InteractionFailed)
	}
}

func (p *Plugin) handleCancelAction(ctx context.Context, eventContext *qqbot.Context, args []string) error {
	if len(args) != 1 || !hasInteractionMember(eventContext.Interaction) {
		return eventContext.Respond(ctx, qqbot.InteractionForbidden)
	}
	interaction := eventContext.Interaction
	p.mu.Lock()
	key, current := p.findVoteLocked(interaction.GroupID, args[0])
	if current == nil || current.status != VoteStatusActive || !time.Now().Before(current.deadline) {
		p.mu.Unlock()
		return eventContext.Respond(ctx, qqbot.InteractionDuplicate)
	}
	previous := cloneVote(current)
	delete(p.votes, key)
	p.mu.Unlock()
	if err := eventContext.Respond(ctx, qqbot.InteractionOK); err != nil {
		p.mu.Lock()
		if _, exists := p.votes[key]; !exists {
			p.votes[key] = previous
		}
		p.mu.Unlock()
		return err
	}
	groupID := qqbot.GroupID(interaction.GroupID)
	p.runAsync(eventContext, func(workContext context.Context) error {
		if err := p.saveState(workContext); err != nil {
			p.mu.Lock()
			if _, exists := p.votes[key]; !exists {
				p.votes[key] = previous
			}
			p.mu.Unlock()
			return p.sendStatus(workContext, groupID, "投票状态保存失败，取消操作未完成。")
		}
		return p.sendStatus(workContext, groupID, "已取消这项禁言投票。")
	})
	return nil
}

func (p *Plugin) handleSettlementRetry(ctx context.Context, eventContext *qqbot.Context, args []string) error {
	if len(args) != 1 || !hasInteractionMember(eventContext.Interaction) {
		return eventContext.Respond(ctx, qqbot.InteractionForbidden)
	}
	interaction := eventContext.Interaction
	p.mu.Lock()
	key, current := p.findVoteLocked(interaction.GroupID, args[0])
	if current == nil || current.status != VoteStatusSettling {
		p.mu.Unlock()
		return eventContext.Respond(ctx, qqbot.InteractionDuplicate)
	}
	previous := cloneVote(current)
	current.lastError = ""
	p.mu.Unlock()
	if err := eventContext.Respond(ctx, qqbot.InteractionOK); err != nil {
		p.mu.Lock()
		if live := p.votes[key]; live != nil && sameVoteState(live, current) {
			p.votes[key] = previous
		}
		p.mu.Unlock()
		return err
	}
	p.runAsync(eventContext, func(workContext context.Context) error {
		p.mu.Lock()
		if live := p.votes[key]; live != nil && live.status == VoteStatusSettling {
			if err := p.saveStateLocked(workContext); err != nil {
				live.lastError = err.Error()
				_ = p.saveStateLocked(context.Background())
				p.mu.Unlock()
				return err
			}
		}
		p.mu.Unlock()
		p.scheduleSettlement(key)
		return nil
	})
	return nil
}

func (p *Plugin) handleSettlementCancel(ctx context.Context, eventContext *qqbot.Context, args []string) error {
	if len(args) != 1 || !hasInteractionMember(eventContext.Interaction) {
		return eventContext.Respond(ctx, qqbot.InteractionForbidden)
	}
	interaction := eventContext.Interaction
	p.mu.Lock()
	key, current := p.findVoteLocked(interaction.GroupID, args[0])
	if current == nil || current.status != VoteStatusSettling {
		p.mu.Unlock()
		return eventContext.Respond(ctx, qqbot.InteractionDuplicate)
	}
	previous := cloneVote(current)
	delete(p.votes, key)
	p.mu.Unlock()
	if err := eventContext.Respond(ctx, qqbot.InteractionOK); err != nil {
		p.mu.Lock()
		if _, exists := p.votes[key]; !exists {
			p.votes[key] = previous
		}
		p.mu.Unlock()
		return err
	}
	p.runAsync(eventContext, func(workContext context.Context) error {
		p.mu.Lock()
		err := p.saveStateLocked(workContext)
		if err != nil {
			p.votes[key] = previous
		}
		p.mu.Unlock()
		if err != nil {
			return p.sendStatus(workContext, previous.groupID, "放弃执行失败，请稍后重试。")
		}
		return p.sendStatus(workContext, previous.groupID, "已放弃这次禁言执行。")
	})
	return nil
}

func (p *Plugin) respondAndSend(ctx context.Context, eventContext *qqbot.Context, message qqbot.OutgoingMessage) error {
	if err := eventContext.Respond(ctx, qqbot.InteractionOK); err != nil {
		return err
	}
	groupID := qqbot.GroupID(eventContext.Interaction.GroupID)
	p.runAsync(eventContext, func(workContext context.Context) error {
		return p.sendGroup(workContext, groupID, message)
	})
	return nil
}

func (p *Plugin) handleMuteListAction(ctx context.Context, eventContext *qqbot.Context, args []string) error {
	page := 0
	if len(args) > 1 {
		return eventContext.Respond(ctx, qqbot.InteractionFailed)
	}
	if len(args) == 1 {
		parsed, ok := parsePage(args[0])
		if !ok {
			return eventContext.Respond(ctx, qqbot.InteractionFailed)
		}
		page = parsed
	}
	if err := eventContext.Respond(ctx, qqbot.InteractionOK); err != nil {
		return err
	}
	groupID := qqbot.GroupID(eventContext.Interaction.GroupID)
	p.runAsync(eventContext, func(workContext context.Context) error {
		return p.sendMuteList(workContext, groupID, page)
	})
	return nil
}

func (p *Plugin) handleUnmute(ctx context.Context, eventContext *qqbot.Context, args []string) error {
	if len(args) != 1 || !hasInteractionMember(eventContext.Interaction) {
		return eventContext.Respond(ctx, qqbot.InteractionForbidden)
	}
	memberID, err := base64.RawURLEncoding.DecodeString(args[0])
	if err != nil || len(memberID) == 0 || eventContext.Interaction.GroupID == "" {
		return eventContext.Respond(ctx, qqbot.InteractionFailed)
	}
	if err := eventContext.Respond(ctx, qqbot.InteractionOK); err != nil {
		return err
	}
	groupID := qqbot.GroupID(eventContext.Interaction.GroupID)
	targetID := qqbot.MemberID(memberID)
	p.runAsync(eventContext, func(workContext context.Context) error {
		if err := p.groups.Unmute(workContext, groupID, targetID); err != nil {
			return p.sendStatus(workContext, groupID, "解除禁言失败："+err.Error())
		}
		return p.sendGroup(workContext, groupID, qqbot.OutgoingMessage{Text: "已解除禁言。", Keyboard: keyboard([]qqbot.KeyboardButton{button("禁言列表", "禁言列表", pageAction("mutes", 0), 2), button("返回面板", "返回面板", action("menu"), 2)})})
	})
	return nil
}

func encodeActionPage(value int) string { return strconv.Itoa(value) }
