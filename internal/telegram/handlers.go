package telegram

import tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

// TODO:
func (b *Bot) handleCommand(message *tgbotapi.Message) {
	switch message.Command() {
	case "getTodaySummary":
		// msg := tgbotapi.NewMessage(message.Chat.ID, )
	}
}
