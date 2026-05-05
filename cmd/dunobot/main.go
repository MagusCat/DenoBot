package main

import (
	"log"
	"os"
	"strings"

	"dunobot/internal/bot"
	"dunobot/internal/bot/commands"
	"dunobot/internal/bot/middleware"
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

	// Read special users from an environment variable as a simple way to configure restrictions
	// e.g. ALLOWED_USERS="user_id_1,user_id_2"
	var specialUsers []string
	if usersEnv := os.Getenv("ALLOWED_USERS"); usersEnv != "" {
		specialUsers = strings.Split(usersEnv, ",")
	}

	dunoBot.RegisterCommand(&commands.DenoCommand{})
	dunoBot.RegisterCommand(&commands.GifCommand{})
	dunoBot.RegisterCommand(&commands.LeetcodeCommand{})
	dunoBot.RegisterCommand(&commands.SillyCommand{
		Restriction: middleware.RestrictionConfig{
			SpecialUsers: specialUsers,
		},
	})

	if err := dunoBot.Run(); err != nil {
		log.Fatalf("Bot encountered an error: %v", err)
	}
}
