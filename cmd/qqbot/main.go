package main

import (
	"context"
	"flag"
	"log/slog"
	"os"

	"dian_go/examples/pingpong"
	"dian_go/pkg/qqbot"
)

func main() {
	flags := flag.NewFlagSet(os.Args[0], flag.ExitOnError)
	configPath := qqbot.AddConfigFlags(flags)
	flags.Parse(os.Args[1:])

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cfg, err := qqbot.LoadConfig(*configPath)
	if err != nil {
		logger.Error("load config failed", "error", err)
		os.Exit(2)
	}

	bot := qqbot.New(cfg, logger)
	if err := bot.Register(pingpong.New()); err != nil {
		logger.Error("register plugin failed", "error", err)
		os.Exit(2)
	}
	logger.Info("qq bot starting")
	if err := bot.Run(context.Background()); err != nil {
		logger.Error("qq bot stopped", "error", err)
		os.Exit(1)
	}
}
