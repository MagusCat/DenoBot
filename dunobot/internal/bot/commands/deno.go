package commands

import (
	"fmt"
	"runtime"

	"github.com/bwmarrin/discordgo"
)

type DenoCommand struct{}

func (c *DenoCommand) Definition() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        "deno",
		Description: "Check the version of the bot and environment",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionSubCommand,
				Name:        "version",
				Description: "Prints version information",
			},
		},
	}
}

func (c *DenoCommand) Handler(s *discordgo.Session, i *discordgo.InteractionCreate) {
	options := i.ApplicationCommandData().Options
	if len(options) == 0 {
		return
	}

	switch options[0].Name {
	case "version":
		content := fmt.Sprintf("🤖 Dunobot Version: 1.0.0\n🐹 Go Version: %s\n💻 OS: %s", runtime.Version(), runtime.GOOS)
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: content,
			},
		})
	}
}
