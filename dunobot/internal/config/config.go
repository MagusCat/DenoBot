package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DiscordToken string
}

func Load() (*Config, error) {
	err := godotenv.Load("configs/.env")

	if err != nil {
		return nil, fmt.Errorf("error loading environment variables: %w", err)
	}

	token := os.Getenv("DISCORD_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("DISCORD_TOKEN environment variable is not set")
	}

	return &Config{
		DiscordToken: token,
	}, nil
}
