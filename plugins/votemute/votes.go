package votemute

import (
	"context"
	"fmt"
	"strings"
	"time"

	"dian_go/pkg/qqbot"
)

func (p *Plugin) handleVoteAction(ctx context.Context, eventContext *qqbot.Context, args []string) error {
	if len(args) != 2 || (args[1] != "yes" && args[1] != "no") {
		return eventContext.Respond(ctx, qqbot.InteractionFailed)
	}
	interaction := eventContext.Interaction
	voterID := interaction.MemberID
	if voterID == "" {
		voterID = interaction.UserID
	}
	if voterID == "" || interaction.GroupID == "" {
		return eventContext.Respond(ctx, qqbot.InteractionFailed)
	}
	p.mu.Lock()
	key, current := p.findVoteLocked(interaction.GroupID, args[0])
	if current == nil || time.Now().After(current.deadline) {
		if key != "" {
			delete(p.votes, key)
		}
		p.mu.Unlock()
		return eventContext.Respond(ctx, qqbot.InteractionDuplicate)
	}
	previous := cloneVote(current)
	choice := args[1] == "yes"
	if old, exists := current.voters[voterID]; exists && old == choice {
		p.mu.Unlock()
		return eventContext.Respond(ctx, qqbot.InteractionDuplicate)
	}
	current.voters[voterID] = choice
	config := p.config
	completed := countYes(current.voters) >= config.Threshold
	if completed {
		delete(p.votes, key)
	}
	snapshot := *current
	snapshot.voters = cloneVotes(current.voters)
	p.mu.Unlock()

	if err := eventContext.Respond(ctx, qqbot.InteractionOK); err != nil {
		return err
	}
	p.runAsync(eventContext, func(workContext context.Context) error {
		return p.applyVoteResult(workContext, key, snapshot, previous, completed, config)
	})
	return nil
}

func (p *Plugin) applyVoteResult(ctx context.Context, key string, snapshot vote, previous *vote, completed bool, config Config) error {
	if err := p.saveState(ctx); err != nil {
		p.restoreVoteAfterSaveFailure(key, &snapshot, previous, completed)
		return p.sendStatus(ctx, snapshot.groupID, "投票状态保存失败，操作未完成，请稍后重试。")
	}
	if completed {
		if err := p.groups.Mute(ctx, snapshot.groupID, snapshot.targetID, time.Now().Add(snapshot.duration)); err != nil {
			p.mu.Lock()
			if _, exists := p.votes[key]; !exists {
				p.votes[key] = &snapshot
			}
			stateErr := p.saveStateLocked(ctx)
			p.mu.Unlock()
			if stateErr != nil {
				return fmt.Errorf("restore failed mute vote: %w", stateErr)
			}
			return p.sendStatus(ctx, snapshot.groupID, fmt.Sprintf("禁言投票已达到 %d 票，但执行禁言失败：%v", config.Threshold, err))
		}
		return p.sendMuteSuccess(ctx, snapshot)
	}
	return p.sendGroup(ctx, snapshot.groupID, p.voteMessage(&snapshot, config.Threshold))
}

func (p *Plugin) restoreVoteAfterSaveFailure(key string, expected, previous *vote, completed bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if completed {
		if _, exists := p.votes[key]; !exists && previous != nil {
			p.votes[key] = previous
		}
		return
	}
	current := p.votes[key]
	if current != nil && sameVoteState(current, expected) {
		p.votes[key] = previous
	}
}

func sameVoteState(left, right *vote) bool {
	if left == nil || right == nil || left.id != right.id || left.groupID != right.groupID || left.targetID != right.targetID || left.deadline != right.deadline || left.duration != right.duration {
		return false
	}
	if len(left.voters) != len(right.voters) {
		return false
	}
	for id, value := range left.voters {
		if right.voters[id] != value {
			return false
		}
	}
	return true
}

func cloneVote(current *vote) *vote {
	if current == nil {
		return nil
	}
	copy := *current
	copy.voters = cloneVotes(current.voters)
	return &copy
}

func (p *Plugin) findVoteLocked(groupID, voteID string) (string, *vote) {
	for key, current := range p.votes {
		if string(current.groupID) == groupID && current.id == voteID {
			return key, current
		}
	}
	return "", nil
}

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

func (p *Plugin) sendMuteSuccess(ctx context.Context, current vote) error {
	return p.sendGroup(ctx, current.groupID, qqbot.OutgoingMessage{
		Text: fmt.Sprintf("禁言投票通过：%s 已被禁言 %s。", current.targetName, formatDuration(current.duration)),
		Keyboard: keyboard(
			[]qqbot.KeyboardButton{
				adminButton("解除禁言", "已解除禁言", action("unmute", encodeMember(string(current.targetID)))),
			},
			[]qqbot.KeyboardButton{
				button("禁言列表", "禁言列表", pageAction("mutes", 0), 2),
				button("返回面板", "返回面板", action("menu"), 2),
			},
		),
	})
}

func (p *Plugin) sendStatus(ctx context.Context, groupID qqbot.GroupID, text string) error {
	return p.sendGroup(ctx, groupID, qqbot.Text(text))
}

func (p *Plugin) sendGroup(ctx context.Context, groupID qqbot.GroupID, message qqbot.OutgoingMessage) error {
	_, err := p.messages.Send(ctx, qqbot.Target{Type: qqbot.ConversationGroup, ID: string(groupID)}, message)
	return err
}

// hasInteractionMember validates the identity needed by the platform-level
// administrator-only button permission. QQ supplies the role check before
// delivering a type-1 permission button interaction; the normalized event
// currently does not expose a member role for an independent second check.
func hasInteractionMember(interaction *qqbot.InteractionEvent) bool {
	return interaction != nil && strings.TrimSpace(interaction.MemberID) != ""
}
