package handlers

import (
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"

	"cettatools-telebot/internal/apis"
	"cettatools-telebot/pkg/utils"
)

func HandleFunfact(ctx *th.Context, message telego.Message) error {
	cmd, _, _ := tu.ParseCommand(message.Text)
	funfact, err := apis.GetRandomFunFact(ctx)
	if err != nil {
		_, err := ctx.Bot().SendMessage(ctx, &telego.SendMessageParams{
			ChatID: tu.ID(message.Chat.ID),
			Text:   err.Error(),
		})
		return err
	}

	content := utils.Lines(
		funfact.Content,
		"",
		utils.Linef("Tags: %s", funfact.TagsString(", ")),
		utils.Linef("Source: %s", funfact.SourceURL),
		"",
		utils.Linef("<i>To see more content like this, type: /%s</i>", cmd),
	)
	parseMode := telego.ModeHTML

	if funfact.Media != nil {
		switch funfact.Media.ContentType {
		case "video/mp4":
			_, err = ctx.Bot().SendVideo(ctx, &telego.SendVideoParams{
				ChatID:    tu.ID(message.Chat.ID),
				Video:     tu.FileFromURL(funfact.Media.URL),
				Caption:   content,
				ParseMode: parseMode,
			})
			return err
		case "image/jpg", "image/jpeg", "image/png":
			_, err = ctx.Bot().SendPhoto(ctx, &telego.SendPhotoParams{
				ChatID:    tu.ID(message.Chat.ID),
				Photo:     tu.FileFromURL(funfact.Media.URL),
				Caption:   content,
				ParseMode: parseMode,
			})
			return err
		}
	}

	// Send as regular message if no media or unsupported content type
	_, err = ctx.Bot().SendMessage(ctx, &telego.SendMessageParams{
		ChatID:    tu.ID(message.Chat.ID),
		Text:      content,
		ParseMode: parseMode,
	})
	return err
}
