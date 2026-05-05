package bot

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"dunobot/internal/bot/commands"

	"github.com/bwmarrin/discordgo"
)

type Bot struct {
	session        *discordgo.Session
	commands       map[string]commands.Command
	registeredCmds []*discordgo.ApplicationCommand
}

func New(token string) (*Bot, error) {
	dg, err := discordgo.New("Bot " + token)
	if err != nil {
		return nil, fmt.Errorf("error creating Discord session: %w", err)
	}

	return &Bot{
		session:  dg,
		commands: make(map[string]commands.Command),
	}, nil
}

func (b *Bot) RegisterCommand(cmd commands.Command) {
	b.commands[cmd.Definition().Name] = cmd
}

func (b *Bot) Run() error {
	b.session.AddHandler(b.ready)
	b.session.AddHandler(b.interactionCreate)

	b.session.Identify.Intents = discordgo.IntentsGuilds | discordgo.IntentsGuildMessages

	err := b.session.Open()
	if err != nil {
		return fmt.Errorf("error opening connection: %w", err)
	}
	defer b.session.Close()

	log.Println("Bot is now running. Registering slash commands...")

	for _, cmd := range b.commands {
		registeredCmd, err := b.session.ApplicationCommandCreate(b.session.State.User.ID, "", cmd.Definition())
		if err != nil {
			log.Printf("Cannot create '%v' command: %v", cmd.Definition().Name, err)
		} else {
			b.registeredCmds = append(b.registeredCmds, registeredCmd)
		}
	}

	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc

	log.Println("Bot is shutting down, cleaning up commands...")

	for _, cmd := range b.registeredCmds {
		err := b.session.ApplicationCommandDelete(b.session.State.User.ID, "", cmd.ID)
		if err != nil {
			log.Printf("Cannot delete '%v' command: %v", cmd.Name, err)
		}
	}

	return nil
}

func (b *Bot) ready(s *discordgo.Session, event *discordgo.Ready) {
	log.Printf("Logged in as: %v#%v", s.State.User.Username, s.State.User.Discriminator)
}

func (b *Bot) interactionCreate(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type == discordgo.InteractionApplicationCommand {
		if cmd, ok := b.commands[i.ApplicationCommandData().Name]; ok {
			cmd.Handler(s, i)
		}
	}
}
