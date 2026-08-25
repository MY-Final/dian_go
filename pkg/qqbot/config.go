package qqbot

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"

	"gopkg.in/yaml.v3"
)

type Duration time.Duration

func (d *Duration) UnmarshalYAML(value *yaml.Node) error {
	parsed, err := time.ParseDuration(value.Value)
	if err != nil {
		return fmt.Errorf("parse duration %q: %w", value.Value, err)
	}
	*d = Duration(parsed)
	return nil
}

func (d Duration) Duration() time.Duration { return time.Duration(d) }

type Config struct {
	AppID          string          `yaml:"app_id"`
	ClientSecret   string          `yaml:"client_secret"`
	APIBaseURL     string          `yaml:"api_base_url"`
	GatewayURL     string          `yaml:"gateway_url"`
	Intents        uint64          `yaml:"intents"`
	Reconnect      ReconnectConfig `yaml:"reconnect"`
	Queue          QueueConfig     `yaml:"queue"`
	HTTPTimeout    Duration        `yaml:"http_timeout"`
	HandlerTimeout Duration        `yaml:"handler_timeout"`
	Dedupe         DedupeConfig    `yaml:"dedupe"`
	Log            LogConfig       `yaml:"log"`
	Plugins        []PluginConfig  `yaml:"plugins"`
}

type ReconnectConfig struct {
	MinDelay Duration `yaml:"min_delay"`
	MaxDelay Duration `yaml:"max_delay"`
}

type QueueConfig struct {
	Capacity int `yaml:"capacity"`
}

type DedupeConfig struct {
	Capacity int      `yaml:"capacity"`
	TTL      Duration `yaml:"ttl"`
}

type LogConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

type PluginConfig struct {
	Name    string         `yaml:"name"`
	Enabled bool           `yaml:"enabled"`
	Config  map[string]any `yaml:"config"`
}

const (
	IntentGroupAndC2C uint64 = 1 << 25
	IntentGroupMember uint64 = 1 << 24
	IntentInteraction uint64 = 1 << 26
)

func DefaultConfig() Config {
	return Config{
		APIBaseURL:     "https://api.bot.qq.com",
		Intents:        IntentGroupAndC2C,
		Reconnect:      ReconnectConfig{MinDelay: Duration(time.Second), MaxDelay: Duration(30 * time.Second)},
		Queue:          QueueConfig{Capacity: 256},
		HTTPTimeout:    Duration(15 * time.Second),
		HandlerTimeout: Duration(30 * time.Second),
		Dedupe:         DedupeConfig{Capacity: 4096, TTL: 10 * Duration(time.Minute)},
		Log:            LogConfig{Level: "info", Format: "text"},
	}
}

func LoadConfig(path string) (Config, error) {
	cfg := DefaultConfig()
	if path == "" {
		path = os.Getenv("QQBOT_CONFIG")
		if path == "" {
			path = "config.yaml"
		}
	}
	if data, err := os.ReadFile(path); err == nil {
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return Config{}, fmt.Errorf("decode config: %w", err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	applyEnv(&cfg)
	return cfg, cfg.Validate()
}

func (c Config) Validate() error {
	if c.AppID == "" || c.ClientSecret == "" {
		return errors.New("app_id and client_secret are required (use config.yaml or QQBOT_APP_ID/QQBOT_CLIENT_SECRET)")
	}
	if c.APIBaseURL == "" {
		return errors.New("api_base_url cannot be empty")
	}
	if c.Queue.Capacity < 1 || c.Dedupe.Capacity < 1 {
		return errors.New("queue.capacity and dedupe.capacity must be positive")
	}
	return nil
}

func applyEnv(c *Config) {
	if value := os.Getenv("QQBOT_APP_ID"); value != "" {
		c.AppID = value
	}
	if value := os.Getenv("QQBOT_CLIENT_SECRET"); value != "" {
		c.ClientSecret = value
	}
	if value := os.Getenv("QQBOT_API_BASE_URL"); value != "" {
		c.APIBaseURL = value
	}
	if value := os.Getenv("QQBOT_GATEWAY_URL"); value != "" {
		c.GatewayURL = value
	}
	if value := os.Getenv("QQBOT_INTENTS"); value != "" {
		if parsed, err := strconv.ParseUint(value, 0, 64); err == nil {
			c.Intents = parsed
		}
	}
}

func AddConfigFlags(fs *flag.FlagSet) *string {
	return fs.String("config", "", "path to YAML configuration")
}
