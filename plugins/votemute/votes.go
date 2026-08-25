package votemute

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"dian_go/pkg/qqbot"
)

func (p *Plugin) handleVoteAction(ctx context.Context, eventContext *qqbot.Context, args []string) error {
	if len(args) != 2 || (args[1] != string(VoteChoiceYes) && args[1] != string(VoteChoiceNo) && args[1] != "abstain") {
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
	choice := VoteChoice(args[1])
	p.mu.Lock()
	key, current := p.findVoteLocked(interaction.GroupID, args[0])
	if current == nil || current.status != VoteStatusActive || !time.Now().Before(current.deadline) {
		p.mu.Unlock()
		return eventContext.Respond(ctx, qqbot.InteractionDuplicate)
	}
	if voterID == string(current.targetID) {
		p.mu.Unlock()
		return eventContext.Respond(ctx, qqbot.InteractionForbidden)
	}
	previous := cloneVote(current)
	old, exists := current.voters[voterID]
	if current.participants == nil {
		current.participants = make(map[string]bool)
	}
	if choice == "abstain" {
		if !exists {
			p.mu.Unlock()
			return eventContext.Respond(ctx, qqbot.InteractionDuplicate)
		}
		delete(current.voters, voterID)
	} else {
		if exists && old == choice {
			p.mu.Unlock()
			return eventContext.Respond(ctx, qqbot.InteractionDuplicate)
		}
		current.voters[voterID] = choice
	}
	current.participants[voterID] = true
	snapshot := cloneVote(current)
	p.mu.Unlock()

	if err := eventContext.Respond(ctx, qqbot.InteractionOK); err != nil {
		p.mu.Lock()
		if live := p.votes[key]; live != nil && sameVoteState(live, snapshot) {
			p.votes[key] = previous
		}
		p.mu.Unlock()
		return err
	}
	p.runAsync(eventContext, func(workContext context.Context) error {
		return p.saveVoteUpdate(workContext, key, snapshot, previous)
	})
	return nil
}

func (p *Plugin) saveVoteUpdate(ctx context.Context, key string, snapshot, previous *vote) error {
	p.mu.Lock()
	if current := p.votes[key]; current == nil || !sameVoteState(current, snapshot) {
		p.mu.Unlock()
		return nil
	}
	err := p.saveStateLocked(ctx)
	if err != nil {
		if current := p.votes[key]; current != nil && sameVoteState(current, snapshot) {
			p.votes[key] = previous
		}
	}
	p.mu.Unlock()
	if err != nil {
		return p.sendStatus(ctx, snapshot.groupID, "投票状态保存失败，操作未完成，请稍后重试。")
	}
	// Voting is intentionally silent. The original vote card remains visible,
	// while the active-votes page can be refreshed when members need current
	// counts. Only settlement publishes a group-wide result.
	return nil
}

func (p *Plugin) finishSettlement(ctx context.Context, key string) error {
	p.mu.Lock()
	current := p.votes[key]
	if current == nil || current.status != VoteStatusSettling {
		p.mu.Unlock()
		return nil
	}
	snapshot := cloneVote(current)
	threshold := p.config.Threshold
	p.mu.Unlock()

	if snapshot.muteApplied {
		return p.finalizeSettledVote(ctx, key, snapshot, true)
	}
	if netApproval(snapshot.voters) < threshold {
		return p.finalizeSettledVote(ctx, key, snapshot, false)
	}
	if p.groups == nil {
		return p.recordSettlementError(ctx, key, snapshot, errors.New("group service is not configured"))
	}
	if err := p.groups.Mute(ctx, snapshot.groupID, snapshot.targetID, time.Now().Add(snapshot.duration)); err != nil {
		return p.recordSettlementError(ctx, key, snapshot, err)
	}
	p.mu.Lock()
	current = p.votes[key]
	if current == nil || current.status != VoteStatusSettling || !sameVoteState(current, snapshot) {
		p.mu.Unlock()
		return nil
	}
	current.muteApplied = true
	snapshot = cloneVote(current)
	err := p.saveStateLocked(ctx)
	p.mu.Unlock()
	if err != nil {
		return p.recordSettlementError(ctx, key, snapshot, fmt.Errorf("save successful mute state: %w", err))
	}
	return p.finalizeSettledVote(ctx, key, snapshot, true)
}

func (p *Plugin) finalizeSettledVote(ctx context.Context, key string, snapshot *vote, muted bool) error {
	p.mu.Lock()
	current := p.votes[key]
	if current == nil || current.status != VoteStatusSettling || !sameVoteState(current, snapshot) {
		p.mu.Unlock()
		return nil
	}
	delete(p.votes, key)
	err := p.saveStateLocked(ctx)
	if err != nil {
		p.votes[key] = current
		p.mu.Unlock()
		return err
	}
	p.mu.Unlock()
	if muted {
		return p.sendMuteSuccess(ctx, *snapshot)
	}
	return p.sendGroup(ctx, snapshot.groupID, p.voteFailureMessage(*snapshot, p.configSnapshot().Threshold))
}

func (p *Plugin) recordSettlementError(ctx context.Context, key string, snapshot *vote, cause error) error {
	p.mu.Lock()
	current := p.votes[key]
	if current == nil || current.status != VoteStatusSettling || !sameVoteState(current, snapshot) {
		p.mu.Unlock()
		return nil
	}
	current.lastError = cause.Error()
	err := p.saveStateLocked(ctx)
	updated := cloneVote(current)
	p.mu.Unlock()
	if err != nil {
		return fmt.Errorf("save settlement error: %w (original: %v)", err, cause)
	}
	if sendErr := p.sendGroup(ctx, updated.groupID, p.settlementFailureMessage(*updated)); sendErr != nil {
		return fmt.Errorf("settlement failed: %v; notify failed: %w", cause, sendErr)
	}
	return nil
}

func sameVoteState(left, right *vote) bool {
	if left == nil || right == nil || left.id != right.id || left.groupID != right.groupID || left.targetID != right.targetID || left.targetName != right.targetName || left.initiatorID != right.initiatorID || left.createdAt != right.createdAt || left.deadline != right.deadline || left.duration != right.duration || left.status != right.status || left.muteApplied != right.muteApplied {
		return false
	}
	if len(left.voters) != len(right.voters) || len(left.participants) != len(right.participants) {
		return false
	}
	for id, value := range left.voters {
		if right.voters[id] != value {
			return false
		}
	}
	for id, value := range left.participants {
		if right.participants[id] != value {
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
	copy.participants = cloneParticipants(current.participants)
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

func countChoice(voters map[string]VoteChoice, choice VoteChoice) int {
	count := 0
	for _, value := range voters {
		if value == choice {
			count++
		}
	}
	return count
}

func netApproval(voters map[string]VoteChoice) int {
	return countChoice(voters, VoteChoiceYes) - countChoice(voters, VoteChoiceNo)
}

func cloneVotes(voters map[string]VoteChoice) map[string]VoteChoice {
	copy := make(map[string]VoteChoice, len(voters))
	for id, choice := range voters {
		copy[id] = choice
	}
	return copy
}

func cloneParticipants(participants map[string]bool) map[string]bool {
	copy := make(map[string]bool, len(participants))
	for id, value := range participants {
		copy[id] = value
	}
	return copy
}

func abstainCount(voters map[string]VoteChoice, participants map[string]bool) int {
	count := 0
	for id := range participants {
		if _, voted := voters[id]; !voted {
			count++
		}
	}
	return count
}

func (p *Plugin) sendMuteSuccess(ctx context.Context, current vote) error {
	return p.sendGroup(ctx, current.groupID, qqbot.OutgoingMessage{
		Text: fmt.Sprintf("禁言投票通过：%s 已被禁言 %s。\n净赞成：%d。\n%s", current.targetName, formatDuration(current.duration), netApproval(current.voters), voterSummaryWithParticipants(current.voters, current.participants)),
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

func (p *Plugin) voteFailureMessage(current vote, threshold int) qqbot.OutgoingMessage {
	yes := countChoice(current.voters, VoteChoiceYes)
	no := countChoice(current.voters, VoteChoiceNo)
	return qqbot.OutgoingMessage{Text: fmt.Sprintf("禁言投票未通过：%s。\n赞成 %d，反对 %d，净赞成 %d/%d。\n%s", current.targetName, yes, no, yes-no, threshold, voterSummaryWithParticipants(current.voters, current.participants)), Keyboard: keyboard([]qqbot.KeyboardButton{button("返回面板", "返回面板", action("menu"), 2)})}
}

func (p *Plugin) settlementFailureMessage(current vote) qqbot.OutgoingMessage {
	return qqbot.OutgoingMessage{Text: fmt.Sprintf("禁言执行失败：%s。\n原因：%s\n净赞成：%d。\n%s", current.targetName, current.lastError, netApproval(current.voters), voterSummaryWithParticipants(current.voters, current.participants)), Keyboard: keyboard(
		[]qqbot.KeyboardButton{adminButton("重试执行", "重试执行", action("retry", current.id))},
		[]qqbot.KeyboardButton{adminButton("放弃执行", "已放弃", action("settle-cancel", current.id))},
	)}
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
// currently does not expose member role for a second check.
func hasInteractionMember(interaction *qqbot.InteractionEvent) bool {
	return interaction != nil && strings.TrimSpace(interaction.MemberID) != ""
}
