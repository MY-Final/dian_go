package votemute

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"dian_go/pkg/qqbot"
)

type Plugin struct {
	mu          sync.Mutex
	config      Config
	sequence    uint64
	votes       map[string]*vote
	messages    qqbot.MessageService
	groups      qqbot.GroupService
	repo        VoteRepository
	logger      *slog.Logger
	asyncWG     sync.WaitGroup
	sweepWG     sync.WaitGroup
	sweepCancel context.CancelFunc
	settling    map[string]bool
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
		config:   defaultConfig(),
		votes:    make(map[string]*vote),
		repo:     repository,
		settling: make(map[string]bool),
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
		if current.status == VoteStatusActive && !now.Before(current.deadline) {
			current.status = VoteStatusSettling
			current.lastError = ""
			changed = true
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
	p.logger = ctx.Logger
	p.votes = loaded
	p.sequence = sequence
	p.mu.Unlock()
	if changed {
		if err := p.saveState(context.Background()); err != nil {
			return fmt.Errorf("claim expired votemute state: %w", err)
		}
	}

	ctx.Events.OnMessage(p.handleCommand)
	ctx.Events.On(qqbot.EventInteraction, p.handleInteraction)
	p.startSettlementLoop()
	for key, current := range loaded {
		if current.status == VoteStatusSettling {
			p.scheduleSettlement(key)
		}
	}
	return nil
}

func (p *Plugin) Close(context.Context) error {
	if p.sweepCancel != nil {
		p.sweepCancel()
	}
	p.sweepWG.Wait()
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

func (p *Plugin) runBackground(work func(context.Context) error) {
	logger := p.logger
	p.asyncWG.Add(1)
	go func() {
		defer p.asyncWG.Done()
		workContext, cancel := context.WithTimeout(context.Background(), defaultAsyncTimeout)
		defer cancel()
		if err := work(workContext); err != nil && logger != nil {
			logger.Error("votemute background action failed", "plugin", p.Name(), "error", err)
		}
	}()
}

func (p *Plugin) startSettlementLoop() {
	ctx, cancel := context.WithCancel(context.Background())
	p.sweepCancel = cancel
	p.sweepWG.Add(1)
	go func() {
		defer p.sweepWG.Done()
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				p.claimExpiredVotes()
			}
		}
	}()
}

func (p *Plugin) claimExpiredVotes() {
	now := time.Now()
	keys := make([]string, 0)
	p.mu.Lock()
	for key, current := range p.votes {
		if current.status == VoteStatusActive && !now.Before(current.deadline) {
			current.status = VoteStatusSettling
			current.lastError = ""
			keys = append(keys, key)
		}
	}
	if len(keys) > 0 {
		if err := p.saveStateLocked(context.Background()); err != nil {
			for _, key := range keys {
				if current := p.votes[key]; current != nil && current.status == VoteStatusSettling {
					current.status = VoteStatusActive
				}
			}
			keys = nil
			if p.logger != nil {
				p.logger.Error("votemute settlement claim failed", "plugin", p.Name(), "error", err)
			}
		}
	}
	p.mu.Unlock()
	for _, key := range keys {
		p.scheduleSettlement(key)
	}
}

func (p *Plugin) scheduleSettlement(key string) {
	p.mu.Lock()
	if p.settling[key] {
		p.mu.Unlock()
		return
	}
	current := p.votes[key]
	if current == nil || current.status != VoteStatusSettling {
		p.mu.Unlock()
		return
	}
	p.settling[key] = true
	p.mu.Unlock()
	p.runBackground(func(ctx context.Context) error {
		defer func() {
			p.mu.Lock()
			delete(p.settling, key)
			p.mu.Unlock()
		}()
		return p.finishSettlement(ctx, key)
	})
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
