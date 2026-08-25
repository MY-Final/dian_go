package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand"
	"sync"
	"time"

	"dian_go/internal/qq/wire"
	"github.com/gorilla/websocket"
)

const (
	OpDispatch       = 0
	OpHeartbeat      = 1
	OpIdentify       = 2
	OpResume         = 6
	OpReconnect      = 7
	OpInvalidSession = 9
	OpHello          = 10
	OpHeartbeatAck   = 11
)

var (
	ErrReconnect      = errors.New("gateway requested reconnect")
	ErrInvalidSession = errors.New("gateway invalidated session")
)

type Config struct {
	URL         string
	Token       string
	TokenSource func(context.Context) (string, error)
	Intents     uint64
	Shard       [2]int
	MinBackoff  time.Duration
	MaxBackoff  time.Duration
	OnHeartbeat func()
	OnReconnect func(error)
}

type Handler func(context.Context, wire.Payload) error

type Client struct {
	cfg     Config
	handler Handler
	logger  *slog.Logger

	mu        sync.RWMutex
	writeMu   sync.Mutex
	conn      *websocket.Conn
	seq       int64
	sessionID string
	resuming  bool
}

func New(cfg Config, handler Handler, logger *slog.Logger) *Client {
	if cfg.Shard == [2]int{} {
		cfg.Shard = [2]int{0, 1}
	}
	if cfg.MinBackoff <= 0 {
		cfg.MinBackoff = time.Second
	}
	if cfg.MaxBackoff <= 0 {
		cfg.MaxBackoff = 30 * time.Second
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &Client{cfg: cfg, handler: handler, logger: logger}
}

func (c *Client) Run(ctx context.Context) error {
	backoff := c.cfg.MinBackoff
	for {
		err := c.connectOnce(ctx)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err == nil {
			backoff = c.cfg.MinBackoff
		} else {
			c.logger.Warn("gateway disconnected", "error", err)
			if c.cfg.OnReconnect != nil {
				c.cfg.OnReconnect(err)
			}
		}
		if errors.Is(err, ErrInvalidSession) {
			c.clearSession()
		}
		delay := backoff
		if delay > c.cfg.MaxBackoff {
			delay = c.cfg.MaxBackoff
		}
		jitter := time.Duration(rand.Int63n(int64(delay/4 + 1)))
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay + jitter):
		}
		if backoff < c.cfg.MaxBackoff {
			backoff *= 2
		}
	}
}

func (c *Client) connectOnce(ctx context.Context) error {
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, c.cfg.URL, nil)
	if err != nil {
		return err
	}
	c.logger.Info("gateway connected")
	c.mu.Lock()
	c.conn = conn
	c.mu.Unlock()
	connectionDone := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			_ = conn.Close()
		case <-connectionDone:
		}
	}()
	defer close(connectionDone)
	defer func() { conn.Close(); c.mu.Lock(); c.conn = nil; c.mu.Unlock() }()

	var hello wire.Payload
	if err := conn.ReadJSON(&hello); err != nil {
		return err
	}
	if hello.Op != OpHello {
		return fmt.Errorf("expected hello, got opcode %d", hello.Op)
	}
	var helloData wire.Hello
	if err := json.Unmarshal(hello.D, &helloData); err != nil {
		return err
	}
	if helloData.HeartbeatInterval <= 0 {
		return errors.New("gateway returned invalid heartbeat interval")
	}
	c.logger.Info("gateway hello received", "heartbeat_interval_ms", helloData.HeartbeatInterval)

	c.mu.RLock()
	sessionID, seq := c.sessionID, c.seq
	c.mu.RUnlock()
	c.resuming = sessionID != ""
	token, err := c.token(ctx)
	if err != nil {
		return err
	}
	if c.resuming {
		c.logger.Info("gateway resuming session")
		if err := c.write(ctx, wire.Payload{Op: OpResume, D: mustJSON(wire.ResumeData{Token: token, SessionID: sessionID, Seq: seq})}); err != nil {
			return err
		}
		c.logger.Info("gateway resume sent", "session_id", sessionID, "sequence", seq)
	} else {
		c.logger.Info("gateway identifying")
		identify := wire.IdentifyData{Token: "QQBot " + token, Intents: c.cfg.Intents, Shard: c.cfg.Shard, Properties: map[string]string{"$os": "linux", "$browser": "dian_go", "$device": "dian_go"}}
		if err := c.write(ctx, wire.Payload{Op: OpIdentify, D: mustJSON(identify)}); err != nil {
			return err
		}
		c.logger.Info("gateway identify sent", "intents", c.cfg.Intents, "shard", c.cfg.Shard)
	}

	heartbeatCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	go c.heartbeat(heartbeatCtx, time.Duration(helloData.HeartbeatInterval)*time.Millisecond)

	for {
		var payload wire.Payload
		if err := conn.ReadJSON(&payload); err != nil {
			return err
		}
		if payload.S != 0 {
			c.mu.Lock()
			c.seq = payload.S
			c.mu.Unlock()
		}
		c.logger.Debug("gateway dispatch received", "type", payload.T, "event_id", payload.ID, "sequence", payload.S)
		switch payload.Op {
		case OpDispatch:
			if c.handler != nil {
				if err := c.handler(ctx, payload); err != nil {
					c.logger.Error("gateway event handler failed", "type", payload.T, "error", err)
				}
			}
		case OpReconnect:
			c.logger.Warn("gateway requested reconnect")
			return ErrReconnect
		case OpInvalidSession:
			c.logger.Warn("gateway invalid session")
			return ErrInvalidSession
		case OpHeartbeatAck:
			c.logger.Debug("gateway heartbeat acknowledged")
		}
	}
}

func (c *Client) heartbeat(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.mu.RLock()
			seq := c.seq
			c.mu.RUnlock()
			if err := c.write(ctx, wire.Payload{Op: OpHeartbeat, D: mustJSON(seq)}); err != nil {
				c.logger.Warn("gateway heartbeat failed", "error", err)
				return
			}
			if c.cfg.OnHeartbeat != nil {
				c.cfg.OnHeartbeat()
			}
		}
	}
}

func (c *Client) write(ctx context.Context, payload wire.Payload) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	c.mu.RLock()
	conn := c.conn
	c.mu.RUnlock()
	if conn == nil {
		return errors.New("gateway connection is not available")
	}
	deadline, ok := ctx.Deadline()
	if ok {
		_ = conn.SetWriteDeadline(deadline)
	}
	return conn.WriteJSON(payload)
}

func (c *Client) clearSession() {
	c.mu.Lock()
	c.sessionID = ""
	c.seq = 0
	c.mu.Unlock()
}

func (c *Client) token(ctx context.Context) (string, error) {
	if c.cfg.TokenSource != nil {
		return c.cfg.TokenSource(ctx)
	}
	if c.cfg.Token == "" {
		return "", errors.New("gateway token is empty")
	}
	return c.cfg.Token, nil
}

func (c *Client) SetSession(id string) {
	c.mu.Lock()
	c.sessionID = id
	c.mu.Unlock()
}

func mustJSON(value any) json.RawMessage {
	data, _ := json.Marshal(value)
	return data
}
