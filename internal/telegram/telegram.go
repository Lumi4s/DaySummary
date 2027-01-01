package telegram

import (
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Bot struct {
	botApi *tgbotapi.BotAPI
}

func CreateBot(token string) (*Bot, error) {
	log.Printf("Creating bot...")
	var bot Bot
	var err error
	bot.botApi, err = tgbotapi.NewBotAPI(token)
	if err != nil {
		return &bot, err
	}

	bot.botApi.Debug = true

	return &bot, nil
}

func (b *Bot) StartBot() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := b.botApi.GetUpdatesChan(u)

	for update := range updates {
		if update.Message != nil {
			if update.Message.IsCommand() {
				go b.handleCommand(update.Message)
			}

			msg := tgbotapi.NewMessage(update.Message.Chat.ID, update.Message.Text)

			b.botApi.Send(msg)
		}
	}
}

// TODO:
func (b *Bot) handleCommand(message *tgbotapi.Message) {
	switch message.Command() {
	case "getTodaySummary":
		// msg := tgbotapi.NewMessage(message.Chat.ID, )
	}
}
