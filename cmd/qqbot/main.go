package main

import (
	"context"
	"flag"
	"log/slog"
	"os"

	"dian_go/examples/pingpong"
	"dian_go/pkg/qqbot"
	"dian_go/plugins/votemute"
)

func main() {
	flags := flag.NewFlagSet(os.Args[0], flag.ExitOnError)
	configPath := qqbot.AddConfigFlags(flags)
	flags.Parse(os.Args[1:])

	logger := slog.Default()
	cfg, err := qqbot.LoadConfig(*configPath)
	if err != nil {
		logger.Error("load config failed", "error", err)
		os.Exit(2)
	}
	logger = qqbot.NewLogger(cfg)

	bot := qqbot.New(cfg, logger)
	if err := bot.Register(pingpong.New()); err != nil {
		logger.Error("register plugin failed", "error", err)
		os.Exit(2)
	}
	if err := bot.Register(votemute.New()); err != nil {
		logger.Error("register plugin failed", "error", err)
		os.Exit(2)
	}
	logger.Info("qq bot starting")
	if err := bot.Run(context.Background()); err != nil {
		logger.Error("qq bot stopped", "error", err)
		os.Exit(1)
	}
}
