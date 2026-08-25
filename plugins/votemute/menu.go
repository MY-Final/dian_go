package votemute

import (
	"fmt"
	"html"
	"sort"
	"strings"
	"time"

	"dian_go/pkg/qqbot"
)

func (p *Plugin) panelMessage() qqbot.OutgoingMessage {
	config := p.configSnapshot()
	return qqbot.OutgoingMessage{
		Markdown: &qqbot.Markdown{Content: fmt.Sprintf("## 投票禁言插件\n\n群聊管理面板\n\n投票门槛：**%d 票**\n默认时长：**%s**\n\n请选择操作：", config.Threshold, formatDuration(config.MuteDuration))},
		Keyboard: keyboard(
			[]qqbot.KeyboardButton{button("发起投票", "发起投票", action("start"), 2), button("禁言列表", "禁言列表", pageAction("mutes", 0), 2)},
			[]qqbot.KeyboardButton{button("进行中投票", "进行中投票", action("votes"), 2), button("规则说明", "规则说明", action("rules"), 2)},
			[]qqbot.KeyboardButton{button("刷新面板", "刷新面板", action("menu"), 2)},
		),
	}
}

func (p *Plugin) rulesMessage() qqbot.OutgoingMessage {
	threshold := p.configSnapshot().Threshold
	return qqbot.OutgoingMessage{
		Markdown: &qqbot.Markdown{Content: fmt.Sprintf("## 投票禁言规则\n\n- 每名成员对一项投票只有一个选择：赞成、反对或弃权；发起人不会自动计票。\n- 点击相反选项会替换原选择，点击弃权会移除自己的票。\n- 投票期间不广播单次投票变化，避免刷屏；可通过进行中投票页面主动刷新统计。\n- 投票窗口默认 5 分钟，窗口结束后统一结算并一次性公布结果，不会提前禁言。\n- 净赞成 = 赞成票 - 反对票；净赞成达到 %d 票才会通过。\n- 例如 4 赞成、1 反对等于净赞成 3，可以通过；3 赞成、1 反对不通过。\n- 未投票和弃权不计入赞成或反对。面板只统计明确点击过弃权的成员，未点击按钮的成员人数无法从互动事件得知。\n- 目标不能是群主、管理员、机器人、未知成员或已经被禁言的成员，目标本人也不能投票。\n- 同一群同一目标只能有一项进行中的投票，不同目标可以并行。\n- 取消投票、重试禁言和放弃执行按钮仅管理员可用。\n- 不填时长默认 10 分钟，裸数字按分钟计算，最长 30 天。", threshold)},
		Keyboard: keyboard([]qqbot.KeyboardButton{button("返回面板", "返回面板", action("menu"), 2)}, []qqbot.KeyboardButton{button("禁言列表", "禁言列表", pageAction("mutes", 0), 2)}),
	}
}

func (p *Plugin) activeVotesMessage(groupID string) qqbot.OutgoingMessage {
	p.mu.Lock()
	items := make([]vote, 0)
	for _, current := range p.votes {
		if string(current.groupID) == groupID && (current.status == VoteStatusSettling || time.Now().Before(current.deadline)) {
			copy := *current
			copy.voters = cloneVotes(current.voters)
			copy.participants = cloneParticipants(current.participants)
			items = append(items, copy)
		}
	}
	p.mu.Unlock()
	sort.Slice(items, func(i, j int) bool { return items[i].targetName < items[j].targetName })
	content := "## 进行中的投票\n\n"
	rows := make([][]qqbot.KeyboardButton, 0, len(items)+2)
	if len(items) == 0 {
		content += "当前没有进行中的投票。"
	} else {
		for _, item := range items {
			status := "投票中"
			if item.status == VoteStatusSettling {
				status = "等待执行"
			}
			content += fmt.Sprintf("- **%s**：%s，净赞成 %d/%d，截止 %s\n%s\n", item.targetName, status, netApproval(item.voters), p.configSnapshot().Threshold, item.deadline.Format("15:04:05"), voterSummaryWithParticipants(item.voters, item.participants))
			if item.lastError != "" {
				content += "\n执行失败：" + item.lastError
			}
			content += "\n"
			if item.status == VoteStatusSettling {
				rows = append(rows, []qqbot.KeyboardButton{adminButton("重试 "+item.targetName, "重试执行", action("retry", item.id)), adminButton("放弃 "+item.targetName, "已放弃", action("settle-cancel", item.id))})
			} else {
				rows = append(rows, []qqbot.KeyboardButton{adminButton("取消 "+item.targetName, "已取消", action("cancel", item.id))})
			}
		}
	}
	rows = append(rows, []qqbot.KeyboardButton{button("刷新投票", "刷新投票", action("votes"), 2)}, []qqbot.KeyboardButton{button("返回面板", "返回面板", action("menu"), 2), button("禁言列表", "禁言列表", pageAction("mutes", 0), 2)})
	return qqbot.OutgoingMessage{Markdown: &qqbot.Markdown{Content: content}, Keyboard: keyboard(rows...)}
}

func (p *Plugin) voteMessage(current *vote, threshold int) qqbot.OutgoingMessage {
	return qqbot.OutgoingMessage{
		Markdown: &qqbot.Markdown{Content: fmt.Sprintf("## 禁言投票\n\n目标：**%s**\n\n净赞成：**%d/%d**\n投票截止：**%s**\n\n%s\n\n每位成员只能保留一个选择；未投票和弃权不计入净赞成。", current.targetName, netApproval(current.voters), threshold, current.deadline.Format("15:04:05"), voterSummaryWithParticipants(current.voters, current.participants))},
		Keyboard: keyboard(
			[]qqbot.KeyboardButton{button("赞成", "已投赞成", action("vote", current.id, "yes"), 2), button("反对", "已投反对", action("vote", current.id, "no"), 2), button("弃权", "已弃权", action("vote", current.id, "abstain"), 2)},
			[]qqbot.KeyboardButton{button("禁言列表", "禁言列表", pageAction("mutes", 0), 2), button("返回面板", "返回面板", action("menu"), 2)},
		),
	}
}

func voterSummary(voters map[string]VoteChoice) string {
	return voterSummaryWithParticipants(voters, nil)
}

func voterSummaryWithParticipants(voters map[string]VoteChoice, participants map[string]bool) string {
	yes := voterMentions(voters, VoteChoiceYes)
	no := voterMentions(voters, VoteChoiceNo)
	return fmt.Sprintf("赞成（%d）：%s\n反对（%d）：%s\n弃权/未投票：%d（仅统计已明确点击弃权的成员；未点击成员无法从互动事件统计）", countChoice(voters, VoteChoiceYes), yes, countChoice(voters, VoteChoiceNo), no, abstainCount(voters, participants))
}

func voterMentions(voters map[string]VoteChoice, choice VoteChoice) string {
	ids := make([]string, 0)
	for id, value := range voters {
		if value == choice && id != "" {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	if len(ids) == 0 {
		return "暂无"
	}
	mentions := make([]string, 0, len(ids))
	for _, id := range ids {
		mentions = append(mentions, `<qqbot-at-user id="`+html.EscapeString(id)+`"/>`)
	}
	return strings.Join(mentions, "、")
}

func keyboard(rows ...[]qqbot.KeyboardButton) *qqbot.Keyboard {
	result := make([]qqbot.KeyboardRow, 0, len(rows))
	for _, row := range rows {
		result = append(result, qqbot.KeyboardRow{Buttons: row})
	}
	return &qqbot.Keyboard{Content: &qqbot.KeyboardContent{Rows: result}}
}

func button(label, visited, data string, permission int) qqbot.KeyboardButton {
	return qqbot.KeyboardButton{ID: data, RenderData: qqbot.ButtonRender{Label: label, VisitedLabel: visited, Style: 1}, Action: qqbot.ButtonAction{Type: 1, Permission: qqbot.ButtonPermission{Type: permission}, Data: data}}
}

func adminButton(label, visited, data string) qqbot.KeyboardButton {
	return button(label, visited, data, 1)
}
