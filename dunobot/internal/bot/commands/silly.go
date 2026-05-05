package commands

import (
	"encoding/json"
	"net/http"

	"dunobot/internal/bot/middleware"

	"github.com/bwmarrin/discordgo"
)

type SillyCommand struct {
	Restriction middleware.RestrictionConfig
}

func (c *SillyCommand) Definition() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        "silly",
		Description: "Show a random cat picture",
	}
}

func (c *SillyCommand) Handler(s *discordgo.Session, i *discordgo.InteractionCreate) {
	handler := middleware.WithRestriction(c.Restriction, func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		type CatResponse []struct {
			URL string `json:"url"`
		}

		resp, err := http.Get("https://api.thecatapi.com/v1/images/search")
		if err != nil {
			s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{Content: "Failed to fetch cat picture!"},
			})
			return
		}
		defer resp.Body.Close()

		var cats CatResponse
		if err := json.NewDecoder(resp.Body).Decode(&cats); err != nil || len(cats) == 0 {
			s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{Content: "Failed to parse cat picture!"},
			})
			return
		}

		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "Here is a silly cat for you! 🐱",
				Embeds: []*discordgo.MessageEmbed{
					{
						Image: &discordgo.MessageEmbedImage{
							URL: cats[0].URL,
						},
					},
				},
			},
		})
	})

	handler(s, i)
}
