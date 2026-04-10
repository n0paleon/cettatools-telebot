package handlers

import (
	"fmt"
	"strings"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"

	"cettatools-telebot/internal/apis"
	"cettatools-telebot/pkg/utils"

	"github.com/samber/lo"
)

func HandleWhois(ctx *th.Context, message telego.Message) error {
	cmd, _, payload := tu.ParseCommand(message.Text)
	if len(payload) == 0 {
		_, err := ctx.Bot().SendMessage(ctx, &telego.SendMessageParams{
			ChatID: tu.ID(message.Chat.ID),
			Text:   fmt.Sprintf("Usage: %s <domain>", cmd),
		})
		return err
	}

	domain := payload[0]

	whoisInfo, err := apis.Whois(ctx, payload[0])
	if err != nil {
		_, err := ctx.Bot().SendMessage(ctx, &telego.SendMessageParams{
			ChatID: tu.ID(message.Chat.ID),
			Text:   err.Error(),
		})
		return err
	}

	lines := []string{
		utils.Linef("<b>WHOIS for domain:</b> %s", utils.EscapeOrDash(domain)),
		"",
	}

	if whoisInfo.Domain != nil {
		lines = append(lines, "<b>Domain:</b>")
		lines = append(lines, utils.Linef("Domain: %s", utils.EscapeOrDash(whoisInfo.Domain.Domain)))
		lines = append(lines, utils.Linef("Punycode: %s", utils.EscapeOrDash(whoisInfo.Domain.Punycode)))
		lines = append(lines, utils.Linef("Name: %s", utils.EscapeOrDash(whoisInfo.Domain.Name)))
		lines = append(lines, utils.Linef("Extension: %s", utils.EscapeOrDash(whoisInfo.Domain.Extension)))
		lines = append(lines, utils.Linef("Whois Server: %s", utils.EscapeOrDash(whoisInfo.Domain.WhoisServer)))
		lines = append(lines, utils.Linef("Status: %s", utils.EscapeOrDash(strings.Join(whoisInfo.Domain.Status, ", "))))
		lines = append(lines, utils.Linef("Name Servers: %s", utils.EscapeOrDash(strings.Join(whoisInfo.Domain.NameServers, ", "))))
		lines = append(lines, utils.Linef("DNSSEC: %s", utils.EscapeOrDash(fmt.Sprintf("%t", whoisInfo.Domain.DNSSec))))
		lines = append(lines, utils.Linef("Created: %s", utils.TimeOrDash(whoisInfo.Domain.CreatedAt)))
		lines = append(lines, utils.Linef("Updated: %s", utils.TimeOrDash(whoisInfo.Domain.UpdatedAt)))
		lines = append(lines, utils.Linef("Expires: %s", utils.TimeOrDash(whoisInfo.Domain.ExpiresAt)))
		lines = append(lines, "")
	}

	if whoisInfo.Registrar != nil {
		lines = append(lines, "<b>Registrar:</b>")
		lines = append(lines, utils.Linef("ID: %s", utils.EscapeOrDash(whoisInfo.Registrar.ID)))
		lines = append(lines, utils.Linef("Name: %s", utils.EscapeOrDash(whoisInfo.Registrar.Name)))
		lines = append(lines, utils.Linef("Organization: %s", utils.EscapeOrDash(whoisInfo.Registrar.Organization)))
		lines = append(lines, utils.Linef("Street: %s", utils.EscapeOrDash(whoisInfo.Registrar.Street)))
		lines = append(lines, utils.Linef("City: %s", utils.EscapeOrDash(whoisInfo.Registrar.City)))
		lines = append(lines, utils.Linef("Province: %s", utils.EscapeOrDash(whoisInfo.Registrar.Province)))
		lines = append(lines, utils.Linef("Postal Code: %s", utils.EscapeOrDash(whoisInfo.Registrar.PostalCode)))
		lines = append(lines, utils.Linef("Country: %s", utils.EscapeOrDash(whoisInfo.Registrar.Country)))
		lines = append(lines, utils.Linef("Phone: %s", utils.EscapeOrDash(whoisInfo.Registrar.Phone)))
		lines = append(lines, utils.Linef("Phone Ext: %s", utils.EscapeOrDash(whoisInfo.Registrar.PhoneExt)))
		lines = append(lines, utils.Linef("Fax: %s", utils.EscapeOrDash(whoisInfo.Registrar.Fax)))
		lines = append(lines, utils.Linef("Fax Ext: %s", utils.EscapeOrDash(whoisInfo.Registrar.FaxExt)))
		lines = append(lines, utils.Linef("Email: %s", utils.EscapeOrDash(whoisInfo.Registrar.Email)))
		lines = append(lines, utils.Linef("Referral URL: %s", utils.EscapeOrDash(whoisInfo.Registrar.ReferralURL)))
		lines = append(lines, "")
	}

	if whoisInfo.Registrant != nil {
		lines = append(lines, "<b>Registrant:</b>")
		lines = append(lines, utils.Linef("ID: %s", utils.EscapeOrDash(whoisInfo.Registrant.ID)))
		lines = append(lines, utils.Linef("Name: %s", utils.EscapeOrDash(whoisInfo.Registrant.Name)))
		lines = append(lines, utils.Linef("Organization: %s", utils.EscapeOrDash(whoisInfo.Registrant.Organization)))
		lines = append(lines, utils.Linef("Street: %s", utils.EscapeOrDash(whoisInfo.Registrant.Street)))
		lines = append(lines, utils.Linef("City: %s", utils.EscapeOrDash(whoisInfo.Registrant.City)))
		lines = append(lines, utils.Linef("Province: %s", utils.EscapeOrDash(whoisInfo.Registrant.Province)))
		lines = append(lines, utils.Linef("Postal Code: %s", utils.EscapeOrDash(whoisInfo.Registrant.PostalCode)))
		lines = append(lines, utils.Linef("Country: %s", utils.EscapeOrDash(whoisInfo.Registrant.Country)))
		lines = append(lines, utils.Linef("Phone: %s", utils.EscapeOrDash(whoisInfo.Registrant.Phone)))
		lines = append(lines, utils.Linef("Phone Ext: %s", utils.EscapeOrDash(whoisInfo.Registrant.PhoneExt)))
		lines = append(lines, utils.Linef("Fax: %s", utils.EscapeOrDash(whoisInfo.Registrant.Fax)))
		lines = append(lines, utils.Linef("Fax Ext: %s", utils.EscapeOrDash(whoisInfo.Registrant.FaxExt)))
		lines = append(lines, utils.Linef("Email: %s", utils.EscapeOrDash(whoisInfo.Registrant.Email)))
		lines = append(lines, utils.Linef("Referral URL: %s", utils.EscapeOrDash(whoisInfo.Registrant.ReferralURL)))
		lines = append(lines, "")
	}

	text := utils.Lines(lines...)

	// Truncate if too long
	text = lo.Substring(text, 0, 4096)

	_, err = ctx.Bot().SendMessage(ctx, &telego.SendMessageParams{
		ChatID:    tu.ID(message.Chat.ID),
		Text:      text,
		ParseMode: telego.ModeHTML,
	})
	return err
}
