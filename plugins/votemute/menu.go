package votemute

import (
	"fmt"
	"sort"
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
	return qqbot.OutgoingMessage{
		Markdown: &qqbot.Markdown{Content: "## 投票禁言规则\n\n- 发起人自动计 1 票，默认需要 3 个不同成员赞成。\n- 每人只能保留一个选择，可以在投票结束前切换。\n- 不填时长默认 10 分钟，裸数字按分钟计算，例如 `10` 表示 10 分钟。\n- 最长禁言 30 天。\n- 群主、管理员、机器人、身份未知成员和发起人自己不能作为目标。\n- 解除禁言、取消投票按钮仅管理员可用。"},
		Keyboard: keyboard([]qqbot.KeyboardButton{button("返回面板", "返回面板", action("menu"), 2)}, []qqbot.KeyboardButton{button("禁言列表", "禁言列表", pageAction("mutes", 0), 2)}),
	}
}

func (p *Plugin) activeVotesMessage(groupID string) qqbot.OutgoingMessage {
	p.mu.Lock()
	items := make([]vote, 0)
	for _, current := range p.votes {
		if string(current.groupID) == groupID && time.Now().Before(current.deadline) {
			copy := *current
			copy.voters = cloneVotes(current.voters)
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
			content += fmt.Sprintf("- **%s**：%d/%d 票，截止 %s\n", item.targetName, countYes(item.voters), p.configSnapshot().Threshold, item.deadline.Format("15:04:05"))
			rows = append(rows, []qqbot.KeyboardButton{adminButton("取消 "+item.targetName, "已取消", action("cancel", item.id))})
		}
	}
	rows = append(rows, []qqbot.KeyboardButton{button("刷新投票", "刷新投票", action("votes"), 2)}, []qqbot.KeyboardButton{button("返回面板", "返回面板", action("menu"), 2), button("禁言列表", "禁言列表", pageAction("mutes", 0), 2)})
	return qqbot.OutgoingMessage{Markdown: &qqbot.Markdown{Content: content}, Keyboard: keyboard(rows...)}
}

func (p *Plugin) voteMessage(current *vote, threshold int) qqbot.OutgoingMessage {
	return qqbot.OutgoingMessage{
		Markdown: &qqbot.Markdown{Content: fmt.Sprintf("## 禁言投票\n\n目标：**%s**\n\n当前赞成：**%d/%d**\n投票截止：**%s**\n\n发起人已计入 1 票。", current.targetName, countYes(current.voters), threshold, current.deadline.Format("15:04:05"))},
		Keyboard: keyboard(
			[]qqbot.KeyboardButton{button("赞成", "已投赞成", action("vote", current.id, "yes"), 2), button("反对", "已投反对", action("vote", current.id, "no"), 2)},
			[]qqbot.KeyboardButton{button("禁言列表", "禁言列表", pageAction("mutes", 0), 2), button("返回面板", "返回面板", action("menu"), 2)},
		),
	}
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
