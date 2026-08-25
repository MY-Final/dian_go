package votemute

import (
	"context"
	"encoding/base64"
	"fmt"
	"strconv"
	"time"

	"dian_go/pkg/qqbot"
)

const mutePageSize = 10

func (p *Plugin) replyMuteList(ctx context.Context, eventContext *qqbot.Context, page int, passive bool) error {
	message := eventContext.Message
	if message == nil {
		return nil
	}
	status, err := p.groups.GetMuteStatus(ctx, qqbot.GroupID(message.Conversation.ID))
	if err != nil {
		return p.replyMessage(ctx, eventContext, qqbot.Text("读取禁言列表失败："+err.Error()))
	}
	view := p.muteListMessage(qqbot.GroupID(message.Conversation.ID), status, page)
	if passive {
		return p.replyMessage(ctx, eventContext, view)
	}
	return p.sendGroup(ctx, qqbot.GroupID(message.Conversation.ID), view)
}

func (p *Plugin) sendMuteList(ctx context.Context, groupID qqbot.GroupID, page int) error {
	status, err := p.groups.GetMuteStatus(ctx, groupID)
	if err != nil {
		return p.sendGroup(ctx, groupID, qqbot.Text("读取禁言列表失败："+err.Error()))
	}
	return p.sendGroup(ctx, groupID, p.muteListMessage(groupID, status, page))
}

func (p *Plugin) muteListMessage(groupID qqbot.GroupID, status qqbot.MuteStatus, page int) qqbot.OutgoingMessage {
	members := status.Members
	totalPages := (len(members) + mutePageSize - 1) / mutePageSize
	if totalPages == 0 {
		totalPages = 1
	}
	if page >= totalPages {
		page = totalPages - 1
	}
	start := page * mutePageSize
	end := start + mutePageSize
	if end > len(members) {
		end = len(members)
	}
	content := fmt.Sprintf("## 当前禁言列表\n\n第 %d/%d 页\n\n", page+1, totalPages)
	if len(members) == 0 {
		content += "当前没有成员被禁言。"
	} else {
		for index, member := range members[start:end] {
			name := member.Username
			if name == "" {
				name = "成员"
			}
			content += fmt.Sprintf("%d. **%s** · 到期 %s\n", start+index+1, name, formatExpire(member.ExpireAt))
		}
	}
	rows := make([][]qqbot.KeyboardButton, 0)
	for index, member := range members[start:end] {
		label := "解除 " + strconv.Itoa(start+index+1)
		rows = append(rows, []qqbot.KeyboardButton{adminButton(label, "已解除", action("unmute", encodeMember(member.MemberID)))})
	}
	navigation := make([]qqbot.KeyboardButton, 0, 3)
	if page > 0 {
		navigation = append(navigation, button("上一页", "上一页", pageAction("mutes", page-1), 2))
	}
	if page+1 < totalPages {
		navigation = append(navigation, button("下一页", "下一页", pageAction("mutes", page+1), 2))
	}
	navigation = append(navigation, button("刷新列表", "刷新列表", pageAction("mutes", page), 2))
	rows = append(rows, navigation, []qqbot.KeyboardButton{button("返回面板", "返回面板", action("menu"), 2)})
	return qqbot.OutgoingMessage{Markdown: &qqbot.Markdown{Content: content}, Keyboard: keyboard(rows...)}
}

func formatExpire(value string) string {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return value
	}
	remaining := time.Until(parsed)
	if remaining <= 0 {
		return "即将到期"
	}
	if remaining >= 24*time.Hour {
		return strconv.Itoa(int(remaining/(24*time.Hour))) + "天后"
	}
	if remaining >= time.Hour {
		return strconv.Itoa(int(remaining/time.Hour)) + "小时后"
	}
	return strconv.Itoa(int(remaining/time.Minute)) + "分钟后"
}

func encodeMember(value string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(value))
}
