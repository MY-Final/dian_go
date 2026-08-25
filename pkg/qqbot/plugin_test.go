package qqbot

import (
	"context"
	"log/slog"
	"testing"
)

type testPlugin struct{ name string }

func (p *testPlugin) Name() string                { return p.name }
func (p *testPlugin) Setup(PluginContext) error   { return nil }
func (p *testPlugin) Close(context.Context) error { return nil }

func TestBotRejectsDuplicatePlugins(t *testing.T) {
	bot := New(DefaultConfig(), slog.Default())
	if err := bot.Register(&testPlugin{name: "same"}); err != nil {
		t.Fatal(err)
	}
	if err := bot.Register(&testPlugin{name: "same"}); err == nil {
		t.Fatal("duplicate plugin was accepted")
	}
}

func TestPluginConfigDefaultsAndOverrides(t *testing.T) {
	bot := New(DefaultConfig(), slog.Default())
	if cfg, enabled := bot.pluginConfig("missing"); !enabled || cfg == nil {
		t.Fatalf("missing config = %#v, enabled = %v", cfg, enabled)
	}
	bot.cfg.Plugins = []PluginConfig{{Name: "disabled", Enabled: false, Config: map[string]any{"mode": "safe"}}}
	cfg, enabled := bot.pluginConfig("disabled")
	if enabled || cfg["mode"] != "safe" {
		t.Fatalf("config = %#v, enabled = %v", cfg, enabled)
	}
}
