package commands

import "github.com/bwmarrin/discordgo"

// Command defines the interface for a Discord application command.
type Command interface {
	Definition() *discordgo.ApplicationCommand
	Handler(s *discordgo.Session, i *discordgo.InteractionCreate)
}
