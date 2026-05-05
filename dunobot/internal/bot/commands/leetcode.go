package commands

import (
	"github.com/bwmarrin/discordgo"
)

type LeetcodeCommand struct{}

func (c *LeetcodeCommand) Definition() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        "leetcode",
		Description: "Find a random problem on LeetCode",
	}
}

func (c *LeetcodeCommand) Handler(s *discordgo.Session, i *discordgo.InteractionCreate) {
	content := "Here is a random LeetCode problem for you to solve: https://leetcode.com/problems/random-one-question/all"

	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: content,
		},
	})
}
