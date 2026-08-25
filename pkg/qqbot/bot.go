package qqbot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"dian_go/internal/qq/api"
	"dian_go/internal/qq/auth"
	"dian_go/internal/qq/dedupe"
	"dian_go/internal/qq/dispatch"
	"dian_go/internal/qq/gateway"
	"dian_go/internal/qq/normalize"
	"dian_go/internal/qq/wire"
)

type Bot struct {
	cfg    Config
	logger *slog.Logger

	mu       sync.RWMutex
	plugins  []Plugin
	handlers map[EventType][]EventHandler
	messages []EventHandler

	api      *api.Client
	services *services
	dispatch *dispatch.Dispatcher
	dedupe   *dedupe.Cache
	gateway  *gateway.Client
	started  bool
	closed   bool
	health   Health
}

type Health struct {
	Connected       bool
	Ready           bool
	LastHeartbeat   time.Time
	LastEvent       time.Time
	Reconnects      int
	EventsProcessed uint64
}

func New(cfg Config, logger *slog.Logger) *Bot {
	if logger == nil {
		logger = slog.Default()
	}
	return &Bot{cfg: cfg, logger: logger, plugins: make([]Plugin, 0), handlers: make(map[EventType][]EventHandler)}
}

func (b *Bot) Register(plugin Plugin) error {
	if plugin == nil {
		return errors.New("plugin cannot be nil")
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, existing := range b.plugins {
		if existing.Name() == plugin.Name() {
			return fmt.Errorf("plugin %q is already registered", plugin.Name())
		}
	}
	b.plugins = append(b.plugins, plugin)
	return nil
}

func (b *Bot) On(eventType EventType, handler EventHandler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[eventType] = append(b.handlers[eventType], handler)
}

func (b *Bot) OnMessage(handler EventHandler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.messages = append(b.messages, handler)
}

func (b *Bot) Health() Health {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.health
}

func (b *Bot) Run(ctx context.Context) error {
	if err := b.cfg.Validate(); err != nil {
		return err
	}
	b.mu.Lock()
	if b.started {
		b.mu.Unlock()
		return errors.New("bot is already running")
	}
	b.started = true
	b.mu.Unlock()

	client := &http.Client{Timeout: b.cfg.HTTPTimeout.Duration()}
	tokenManager := &auth.Manager{AppID: b.cfg.AppID, ClientSecret: b.cfg.ClientSecret, Endpoint: stringsTrimRight(b.cfg.APIBaseURL) + "/app/getAppAccessToken", HTTPClient: client}
	b.api = &api.Client{BaseURL: b.cfg.APIBaseURL, HTTPClient: client, Token: tokenManager}
	b.services = &services{api: b.api, logger: b.logger}
	b.dedupe = dedupe.New(b.cfg.Dedupe.Capacity, b.cfg.Dedupe.TTL.Duration())
	b.dispatch = dispatch.New(ctx, b.cfg.Queue.Capacity, func(item dispatch.Item) { b.handleEvent(item.Value.(Event)) })

	registrar := &registrar{bot: b}
	storage := NewMemoryStorage()
	intents := b.requiredIntents()
	for _, plugin := range b.plugins {
		pluginConfig, enabled := b.pluginConfig(plugin.Name())
		if !enabled {
			b.logger.Info("plugin disabled", "plugin", plugin.Name())
			continue
		}
		if provider, ok := plugin.(IntentProvider); ok {
			intents |= provider.RequiredIntents()
		}
		if err := plugin.Setup(PluginContext{Events: registrar, Messages: b.services, Groups: b.services, JoinApprovals: b.services, Interactions: b.services, Storage: storage, Logger: b.logger, Config: pluginConfig}); err != nil {
			b.logger.Error("plugin setup failed", "plugin", plugin.Name(), "error", err)
		} else {
			b.logger.Info("plugin enabled", "plugin", plugin.Name())
		}
	}
	defer b.shutdownPlugins()
	defer b.dispatch.Close()

	gatewayURL := b.cfg.GatewayURL
	if gatewayURL == "" {
		var response struct {
			URL string `json:"url"`
		}
		if err := b.api.Do(ctx, http.MethodGet, "/gateway", nil, &response); err != nil {
			return fmt.Errorf("get gateway url: %w", err)
		}
		gatewayURL = response.URL
	}
	b.gateway = gateway.New(gateway.Config{
		URL: gatewayURL, TokenSource: tokenManager.Token, Intents: intents,
		MinBackoff: b.cfg.Reconnect.MinDelay.Duration(), MaxBackoff: b.cfg.Reconnect.MaxDelay.Duration(),
		OnHeartbeat: func() { b.setHealth(func(h *Health) { h.LastHeartbeat = time.Now() }) },
		OnReconnect: func(error) { b.setHealth(func(h *Health) { h.Reconnects++ }) },
	}, b.handlePayload, b.logger)
	b.setHealth(func(h *Health) { h.Connected = true })
	err := b.gateway.Run(ctx)
	b.setHealth(func(h *Health) { h.Connected = false; h.Ready = false })
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}

func (b *Bot) shutdownPlugins() {
	b.mu.RLock()
	plugins := append([]Plugin(nil), b.plugins...)
	b.mu.RUnlock()
	closeCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for i := len(plugins) - 1; i >= 0; i-- {
		if err := plugins[i].Close(closeCtx); err != nil {
			b.logger.Error("plugin close failed", "plugin", plugins[i].Name(), "error", err)
		}
	}
}

func (b *Bot) pluginConfig(name string) (map[string]any, bool) {
	for _, setting := range b.cfg.Plugins {
		if setting.Name == name {
			if setting.Config == nil {
				setting.Config = map[string]any{}
			}
			return setting.Config, setting.Enabled
		}
	}
	return map[string]any{}, true
}

func (b *Bot) requiredIntents() uint64 {
	intents := b.cfg.Intents
	for _, plugin := range b.plugins {
		if provider, ok := plugin.(IntentProvider); ok {
			intents |= provider.RequiredIntents()
		}
	}
	return intents
}

type registrar struct{ bot *Bot }

func (r *registrar) On(eventType EventType, handler EventHandler) { r.bot.On(eventType, handler) }
func (r *registrar) OnMessage(handler EventHandler)               { r.bot.OnMessage(handler) }

func (b *Bot) handlePayload(ctx context.Context, payload wire.Payload) error {
	event, key, err := b.normalize(payload)
	if err != nil {
		return err
	}
	if event.Type == "" {
		return nil
	}
	b.setHealth(func(h *Health) { h.LastEvent = time.Now() })
	if key == "" {
		key = "system:" + string(event.Type)
	}
	return b.dispatch.Submit(ctx, key, event)
}

func (b *Bot) normalize(payload wire.Payload) (Event, string, error) {
	eventType := EventType(payload.T)
	event := Event{ID: payload.ID, Sequence: payload.S, Type: eventType, ReceivedAt: time.Now(), Raw: append([]byte(nil), payload.D...)}
	switch eventType {
	case EventReady:
		var ready struct {
			SessionID string `json:"session_id"`
		}
		if err := json.Unmarshal(payload.D, &ready); err != nil {
			return Event{}, "", err
		}
		if b.gateway != nil {
			b.gateway.SetSession(ready.SessionID)
		}
		b.setHealth(func(h *Health) { h.Ready = true })
		b.logger.Info("gateway ready", "session_id", ready.SessionID, "sequence", event.Sequence)
	case EventResumed:
		b.setHealth(func(h *Health) { h.Ready = true })
		b.logger.Info("gateway resumed", "sequence", event.Sequence)
	case EventGroupAtMessage, EventGroupMessage, EventC2CMessage:
		rawMessage, err := normalize.MessageEvent(string(eventType), payload)
		if err != nil {
			return Event{}, "", err
		}
		conversation := Conversation{Type: ConversationC2C, ID: rawMessage.UserOpenID}
		if rawMessage.GroupOpenID != "" {
			conversation = Conversation{Type: ConversationGroup, ID: rawMessage.GroupOpenID}
		}
		message := MessageEvent{ID: rawMessage.ID, MessageSeq: rawMessage.MessageSeq, Content: rawMessage.Content, Author: User{ID: rawMessage.Author.ID, Username: rawMessage.Author.Username, Bot: rawMessage.Author.Bot, UserOpenID: rawMessage.Author.UserOpenID, MemberOpenID: rawMessage.Author.MemberOpenID, MemberRole: rawMessage.Author.MemberRole}, Conversation: conversation, Timestamp: rawMessage.Timestamp, MessageType: rawMessage.MessageType, Scene: MessageScene{Source: rawMessage.Scene.Source, Ext: rawMessage.Scene.Ext}}
		for _, value := range rawMessage.Mentions {
			message.Mentions = append(message.Mentions, User{ID: value.ID, Username: value.Username, Bot: value.Bot, UserOpenID: value.UserOpenID, MemberOpenID: value.MemberOpenID, MemberRole: value.MemberRole})
		}
		for _, value := range rawMessage.Attachments {
			message.Attachments = append(message.Attachments, Attachment{URL: value.URL, Filename: value.Filename, ContentType: value.ContentType, Width: value.Width, Height: value.Height, Size: value.Size})
		}
		if message.Author.Bot {
			return Event{}, "", nil
		}
		dedupeKey := string(eventType) + ":" + message.ID + ":" + strconv.FormatInt(message.MessageSeq, 10)
		if index := message.Scene.Ext["msg_idx"]; index != "" {
			dedupeKey = string(eventType) + ":" + index
		}
		if b.dedupe.Seen(dedupeKey) {
			return Event{}, "", nil
		}
		event.Data = message
		return event, message.Conversation.Key(), nil
	case EventGroupJoin:
		rawValue, err := normalize.JoinRequest(payload)
		if err != nil {
			return Event{}, "", err
		}
		value := JoinRequestEvent{GroupID: rawValue.GroupID, JoinRequestID: rawValue.JoinRequestID, MemberID: rawValue.MemberID, Username: rawValue.Username, ApplyAt: rawValue.ApplyAt, ApplySource: rawValue.ApplySource, InvitedBy: rawValue.InvitedBy, VerifyMessage: rawValue.VerifyMessage, RiskTips: rawValue.RiskTips}
		event.Data = value
		return event, "group:" + value.GroupID, nil
	case EventGroupMemberAdd, EventGroupMemberRem:
		rawValue, err := normalize.MemberEvent(payload)
		if err != nil {
			return Event{}, "", err
		}
		value := GroupMemberEvent{GroupID: rawValue.GroupID, MemberID: rawValue.MemberID, UserID: rawValue.UserID, At: rawValue.At}
		event.Data = value
		return event, "group:" + value.GroupID, nil
	case EventInteraction:
		rawValue, err := normalize.InteractionEvent(payload)
		if err != nil {
			return Event{}, "", err
		}
		interactionID := rawValue.ID
		if interactionID == "" {
			// Older fixtures and some proxies put the interaction ID on the
			// gateway envelope. QQ's native gateway puts it in d.id.
			interactionID = event.ID
		}
		value := InteractionEvent{ID: interactionID, Type: rawValue.Type, Scene: rawValue.Scene, ChatType: rawValue.ChatType, GroupID: rawValue.GroupID, MemberID: rawValue.MemberID, UserID: rawValue.UserID, Timestamp: rawValue.Timestamp, ButtonID: rawValue.ButtonID, ButtonData: rawValue.ButtonData}
		event.ID = interactionID
		event.Data = value
		if value.GroupID != "" {
			// Interaction callbacks have a much shorter acknowledgement window
			// than ordinary events. Keep them serialized with each other while
			// allowing a slow message handler to continue on the normal lane.
			return event, "interaction:group:" + value.GroupID, nil
		}
		return event, "interaction:c2c:" + value.UserID, nil
	default:
		var value any
		if len(payload.D) > 0 {
			_ = json.Unmarshal(payload.D, &value)
		}
		event.Data = value
	}
	return event, "", nil
}

func (b *Bot) handleEvent(event Event) {
	b.mu.RLock()
	handlers := append([]EventHandler(nil), b.handlers[event.Type]...)
	messageHandlers := append([]EventHandler(nil), b.messages...)
	b.mu.RUnlock()
	var message *MessageEvent
	var interaction *InteractionEvent
	if value, ok := event.Data.(MessageEvent); ok {
		message = &value
	}
	if value, ok := event.Data.(InteractionEvent); ok {
		interaction = &value
	}
	ctx := &Context{Event: event, Message: message, Interaction: interaction, Messages: b.services, Groups: b.services, JoinApprovals: b.services, Interactions: b.services, Logger: b.logger, Timeout: b.cfg.HandlerTimeout.Duration()}
	if message != nil {
		handlers = append(handlers, messageHandlers...)
	}
	for _, handler := range handlers {
		handlerCtx, cancel := context.WithTimeout(context.Background(), b.cfg.HandlerTimeout.Duration())
		err := handler(handlerCtx, ctx)
		cancel()
		if err != nil {
			b.logger.Error("event handler failed", "event_type", event.Type, "event_id", event.ID, "error", err)
		}
	}
	b.setHealth(func(h *Health) { h.EventsProcessed++ })
}

func (b *Bot) setHealth(update func(*Health)) { b.mu.Lock(); update(&b.health); b.mu.Unlock() }
func stringsTrimRight(value string) string {
	for len(value) > 0 && value[len(value)-1] == '/' {
		value = value[:len(value)-1]
	}
	return value
}

type services struct {
	api    *api.Client
	logger *slog.Logger
}

func (s *services) Send(ctx context.Context, target Target, message OutgoingMessage) (*SentMessage, error) {
	return s.send(ctx, target, message, "", 0)
}

func (s *services) Reply(ctx context.Context, event MessageEvent, message OutgoingMessage) (*SentMessage, error) {
	return s.send(ctx, Target{Type: event.Conversation.Type, ID: event.Conversation.ID}, message, event.ID, 1)
}

func (s *services) send(ctx context.Context, target Target, message OutgoingMessage, messageID string, messageSeq int64) (*SentMessage, error) {
	body := map[string]any{}
	if message.Markdown != nil {
		body["msg_type"] = 2
		body["markdown"] = message.Markdown
	} else if message.Text != "" {
		body["msg_type"] = 0
		body["content"] = message.Text
	} else {
		return nil, errors.New("outgoing message is empty")
	}
	if message.Keyboard != nil {
		body["keyboard"] = message.Keyboard
	}
	if messageID != "" {
		body["msg_id"] = messageID
		body["msg_seq"] = messageSeq
	}
	path := ""
	switch target.Type {
	case ConversationGroup:
		path = "/v2/groups/" + url.PathEscape(target.ID) + "/messages"
	case ConversationC2C:
		path = "/v2/users/" + url.PathEscape(target.ID) + "/messages"
	default:
		return nil, fmt.Errorf("unsupported target type %q", target.Type)
	}
	var response struct {
		ID      string `json:"id"`
		Content string `json:"content"`
	}
	if err := s.api.Do(ctx, http.MethodPost, path, body, &response); err != nil {
		return nil, err
	}
	return &SentMessage{ID: response.ID, Target: target, Content: response.Content}, nil
}

func (s *services) Respond(ctx context.Context, interaction InteractionEvent, code InteractionResponseCode) error {
	if interaction == (InteractionEvent{}) || (interaction.Type != 11 && interaction.Type != 12) {
		return nil
	}
	if interaction.ID == "" {
		return errors.New("interaction ID is empty")
	}
	return s.api.Do(ctx, http.MethodPut, "/interactions/"+url.PathEscape(interaction.ID), map[string]any{"code": int(code)}, nil)
}

func (s *services) Mute(ctx context.Context, groupID GroupID, memberID MemberID, expireAt time.Time) error {
	body := map[string]any{"members": []map[string]any{{"op": "add", "member_openid": string(memberID), "mute_expire_at": expireAt.Format(time.RFC3339)}}}
	return s.api.Do(ctx, http.MethodPost, "/v2/groups/"+url.PathEscape(string(groupID))+"/restrict_chat_setting", body, nil)
}

func (s *services) Unmute(ctx context.Context, groupID GroupID, memberID MemberID) error {
	body := map[string]any{"members": []map[string]any{{"op": "del", "member_openid": string(memberID), "mute_expire_at": ""}}}
	return s.api.Do(ctx, http.MethodPost, "/v2/groups/"+url.PathEscape(string(groupID))+"/restrict_chat_setting", body, nil)
}

func (s *services) GetMuteStatus(ctx context.Context, groupID GroupID) (MuteStatus, error) {
	var response struct {
		GlobalRule struct {
			Mode string `json:"mode"`
		} `json:"global_rule"`
		Members []struct {
			MemberID string `json:"member_openid"`
			Username string `json:"username"`
			ExpireAt string `json:"mute_expire_at"`
		} `json:"members"`
	}
	err := s.api.Do(ctx, http.MethodGet, "/v2/groups/"+url.PathEscape(string(groupID))+"/restrict_chat_setting", nil, &response)
	status := MuteStatus{GlobalMode: response.GlobalRule.Mode}
	for _, member := range response.Members {
		status.Members = append(status.Members, MutedMember{MemberID: member.MemberID, Username: member.Username, ExpireAt: member.ExpireAt})
	}
	return status, err
}

func (s *services) List(ctx context.Context, query JoinRequestQuery) ([]JoinRequest, error) {
	path := "/v2/groups/" + url.PathEscape(query.GroupID) + "/join_request_list"
	values := url.Values{}
	if query.Page != "" {
		values.Set("cursor", query.Page)
	}
	if query.Limit > 0 {
		values.Set("limit", strconv.Itoa(query.Limit))
	}
	if encoded := values.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var response struct {
		List []struct {
			ID          string `json:"join_request_id"`
			MemberID    string `json:"member_openid"`
			Username    string `json:"username"`
			ApplyAt     string `json:"apply_at"`
			ApplySource string `json:"apply_source"`
			InvitedBy   string `json:"invited_by"`
			RiskTips    string `json:"risk_tips"`
			VerifyInfo  struct {
				VerifyMessage string `json:"verify_message"`
			} `json:"verify_info"`
		} `json:"list"`
	}
	if err := s.api.Do(ctx, http.MethodGet, path, nil, &response); err != nil {
		return nil, err
	}
	result := make([]JoinRequest, 0, len(response.List))
	for _, item := range response.List {
		result = append(result, JoinRequest{GroupID: query.GroupID, JoinRequestID: item.ID, MemberID: item.MemberID, Username: item.Username, ApplyAt: item.ApplyAt, ApplySource: item.ApplySource, InvitedBy: item.InvitedBy, VerifyMessage: item.VerifyInfo.VerifyMessage, RiskTips: item.RiskTips})
	}
	return result, nil
}

func (s *services) Approve(ctx context.Context, request JoinRequest) error {
	return s.joinAction(ctx, request, "approve", "", false)
}
func (s *services) Decline(ctx context.Context, request JoinRequest, reason string, blacklist bool) error {
	return s.joinAction(ctx, request, "decline", reason, blacklist)
}
func (s *services) joinAction(ctx context.Context, request JoinRequest, action, reason string, blacklist bool) error {
	body := map[string]any{"op": action, "join_request_id": request.JoinRequestID}
	if reason != "" {
		body["reject_reason"] = reason
	}
	if blacklist {
		body["add_to_member_blacklist"] = true
	}
	path := "/v2/groups/" + url.PathEscape(request.GroupID) + "/approval_join_request/" + url.PathEscape(request.MemberID)
	return s.api.Do(ctx, http.MethodPost, path, body, nil)
}
