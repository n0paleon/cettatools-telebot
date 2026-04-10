package handlers

import (
	"fmt"
	"time"

	"cettatools-telebot/pkg/utils"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
)

func HandleDefault(ctx *th.Context, message telego.Message) error {
	_, err := ctx.Bot().SendMessage(ctx, &telego.SendMessageParams{
		ChatID: tu.ID(message.Chat.ID),
		Text:   "Sorry, I don't understand you. Type /start to view the menu.",
	})
	return err
}

func HandlePing(ctx *th.Context, message telego.Message) error {
	latency := time.Since(time.Unix(int64(message.Date), 0)).Milliseconds()
	text := fmt.Sprintf("Pong! Latency: %d ms", latency)
	_, err := ctx.Bot().SendMessage(ctx, &telego.SendMessageParams{
		ChatID: tu.ID(message.Chat.ID),
		Text:   text,
	})
	return err
}

func HandleStart(ctx *th.Context, message telego.Message) error {
	username := message.From.Username

	text := utils.Lines(
		utils.Linef("Hello %s!", username),
		"",
		"My name is <b>CettaBot</b>, a versatile bot that's here to help you selflessly.",
		"",
		"Here are the available features:",
		"",
		"/whois [domain] - Get WHOIS information for a domain",
		"/funfact or /fact - Get a random fun fact",
		"/ping - Check latency",
	)

	_, err := ctx.Bot().SendMessage(ctx, &telego.SendMessageParams{
		ChatID:    tu.ID(message.Chat.ID),
		Text:      text,
		ParseMode: telego.ModeHTML,
	})
	return err
}
