package commands

import (
	"github.com/bwmarrin/discordgo"
)

type GifCommand struct{}

func (c *GifCommand) Definition() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        "gif",
		Description: "Send a gif from the web",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "url",
				Description: "URL of the gif to send",
				Required:    true,
			},
		},
	}
}

func (c *GifCommand) Handler(s *discordgo.Session, i *discordgo.InteractionCreate) {
	url := i.ApplicationCommandData().Options[0].StringValue()

	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "Here is your GIF:",
			Embeds: []*discordgo.MessageEmbed{
				{
					Image: &discordgo.MessageEmbedImage{
						URL: url,
					},
				},
			},
		},
	})
}
