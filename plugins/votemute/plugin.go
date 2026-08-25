package votemute

import (
	"context"
	"sync"
	"sync/atomic"

	"dian_go/pkg/qqbot"
)

type Plugin struct {
	mu       sync.Mutex
	config   Config
	sequence uint64
	votes    map[string]*vote
	messages qqbot.MessageService
	groups   qqbot.GroupService
}

func New() *Plugin {
	return &Plugin{
		config: defaultConfig(),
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

func (p *Plugin) nextID() string {
	return uintString(atomic.AddUint64(&p.sequence, 1))
}

func (p *Plugin) configSnapshot() Config {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.config
}

func uintString(value uint64) string {
	const digits = "0123456789"
	if value == 0 {
		return "0"
	}
	var buffer [20]byte
	index := len(buffer)
	for value > 0 {
		index--
		buffer[index] = digits[value%10]
		value /= 10
	}
	return string(buffer[index:])
}
