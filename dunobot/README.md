# Dunobot

A Discord bot built with Go using the `discordgo` library.

## Architecture

This project follows the standard Go project layout:
- `/cmd/dunobot`: Entry point for the application.
- `/internal/bot`: Bot logic and discordgo handlers.
- `/internal/config`: Configuration and environment loading.
- `/configs`: Configuration templates.

## Requirements

- Go 1.20+
- A Discord Bot Token

## Setup & Deployment

1. Clone the repository.
2. Create a `.env` file in the root directory using the `.env.example` template:
   ```bash
   cp configs/.env.example .env
   ```
3. Add your bot token to the `.env` file:
   ```env
   DISCORD_TOKEN=your_token_here
   ```
4. Build the application:
   ```bash
   go build -o bin/dunobot ./cmd/dunobot
   ```
5. Run the bot:
   ```bash
   ./bin/dunobot
   ```

## Best Practices

- **Configuration**: Uses environment variables for configuration to allow easy deployments (e.g. Docker, Heroku, VPS).
- **KISS/DRY/SOLID**: Clean separation of concerns. The `main.go` file is small and only assembles components, the `config` package only reads environment context, and the `bot` package contains the Discord connection and routing logic.
- **Security**: The `.gitignore` prevents accidentally pushing your `.env` to GitHub or other VCS.
