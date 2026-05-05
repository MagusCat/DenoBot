package main

import (
	"log"

	"dunobot/internal/bot"
	"dunobot/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	dunoBot, err := bot.New(cfg.DiscordToken)
	if err != nil {
		log.Fatalf("Failed to initialize bot: %v", err)
	}

	if err := dunoBot.Run(); err != nil {
		log.Fatalf("Bot encountered an error: %v", err)
	}
}
