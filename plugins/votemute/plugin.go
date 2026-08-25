package votemute

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"dian_go/pkg/qqbot"
)

type Plugin struct {
	mu       sync.Mutex
	config   Config
	sequence uint64
	votes    map[string]*vote
	messages qqbot.MessageService
	groups   qqbot.GroupService
	repo     VoteRepository
	asyncWG  sync.WaitGroup
}

func New() *Plugin {
	return NewWithDataDir("data")
}

// NewWithDataDir creates a plugin backed by dataDir/votemute/votes.json.
func NewWithDataDir(dataDir string) *Plugin {
	return NewWithRepository(newJSONVoteRepository(dataDir))
}

// NewWithRepository creates a plugin with a replaceable vote repository.
func NewWithRepository(repository VoteRepository) *Plugin {
	if repository == nil {
		repository = newJSONVoteRepository("data")
	}
	return &Plugin{
		config: defaultConfig(),
		votes:  make(map[string]*vote),
		repo:   repository,
	}
}

func (p *Plugin) Name() string { return "votemute" }

func (p *Plugin) RequiredIntents() uint64 { return qqbot.IntentInteraction }

func (p *Plugin) Setup(ctx qqbot.PluginContext) error {
	config := loadConfig(ctx.Config)
	state, err := p.repo.Load(context.Background())
	if err != nil {
		return fmt.Errorf("load votemute state: %w", err)
	}
	loaded := make(map[string]*vote, len(state.Votes))
	sequence := state.Sequence
	changed := false
	now := time.Now()
	for _, record := range state.Votes {
		current := storedVote(record)
		if now.After(current.deadline) {
			changed = true
			continue
		}
		loaded[voteKey(current.groupID, string(current.targetID))] = current
		if value := parseSequence(current.id); value > sequence {
			sequence = value
		}
	}
	p.mu.Lock()
	p.config = config
	p.messages = ctx.Messages
	p.groups = ctx.Groups
	p.votes = loaded
	p.sequence = sequence
	p.mu.Unlock()
	if changed {
		if err := p.saveState(context.Background()); err != nil {
			return fmt.Errorf("clean expired votemute state: %w", err)
		}
	}

	ctx.Events.OnMessage(p.handleCommand)
	ctx.Events.On(qqbot.EventInteraction, p.handleInteraction)
	return nil
}

func (p *Plugin) Close(context.Context) error {
	p.asyncWG.Wait()
	return nil
}

func (p *Plugin) runAsync(eventContext *qqbot.Context, work func(context.Context) error) {
	if eventContext == nil {
		return
	}
	timeout := eventContext.Timeout
	if timeout <= 0 {
		timeout = defaultAsyncTimeout
	}
	logger := eventContext.Logger
	p.asyncWG.Add(1)
	go func() {
		defer p.asyncWG.Done()
		workContext, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		if err := work(workContext); err != nil && logger != nil {
			logger.Error("votemute background action failed", "plugin", p.Name(), "error", err)
		}
	}()
}

func (p *Plugin) waitAsync() {
	p.asyncWG.Wait()
}

func (p *Plugin) saveState(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.repo.Save(ctx, p.stateLocked())
}

func (p *Plugin) saveStateLocked(ctx context.Context) error {
	return p.repo.Save(ctx, p.stateLocked())
}

func (p *Plugin) stateLocked() VoteState {
	state := VoteState{Sequence: p.sequence, Votes: make([]VoteRecord, 0, len(p.votes))}
	for _, current := range p.votes {
		state.Votes = append(state.Votes, voteRecord(current))
	}
	return state
}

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
