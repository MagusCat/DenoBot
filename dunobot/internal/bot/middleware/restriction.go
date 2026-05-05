package middleware

import (
	"github.com/bwmarrin/discordgo"
)

// RestrictionConfig defines the rules for command restrictions
type RestrictionConfig struct {
	AllowedRoles    []string
	AllowedChannels []string
	SpecialUsers    []string
}

// IsAllowed verifies if the interaction user is allowed to execute the command.
func (c *RestrictionConfig) IsAllowed(s *discordgo.Session, i *discordgo.InteractionCreate) bool {
	// If no restrictions are set, allow all.
	if len(c.AllowedRoles) == 0 && len(c.AllowedChannels) == 0 && len(c.SpecialUsers) == 0 {
		return true
	}

	// 1. Check special users
	if i.Member != nil {
		for _, u := range c.SpecialUsers {
			if i.Member.User.ID == u {
				return true
			}
		}
	} else if i.User != nil {
		for _, u := range c.SpecialUsers {
			if i.User.ID == u {
				return true
			}
		}
	}

	// 2. Check allowed channels
	for _, ch := range c.AllowedChannels {
		if i.ChannelID == ch {
			return true
		}
	}

	// 3. Check roles
	if i.Member != nil {
		for _, r := range c.AllowedRoles {
			for _, memberRole := range i.Member.Roles {
				if r == memberRole {
					return true
				}
			}
		}
	}

	return false
}

// WithRestriction wraps a command handler with the restriction checks.
func WithRestriction(cfg RestrictionConfig, next func(*discordgo.Session, *discordgo.InteractionCreate)) func(*discordgo.Session, *discordgo.InteractionCreate) {
	return func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		if !cfg.IsAllowed(s, i) {
			s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "You do not have permission to use this command in this context.",
					Flags:   discordgo.MessageFlagsEphemeral,
				},
			})
			return
		}
		next(s, i)
	}
}
