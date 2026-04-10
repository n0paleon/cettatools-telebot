package handlers

import (
	th "github.com/mymmrac/telego/telegohandler"
)

func RouteMessage(bh *th.BotHandler) {
	bh.HandleMessage(HandleStart, th.Or(th.CommandEqual("start"), th.CommandEqual("menu")))
	bh.HandleMessage(HandleWhois, th.CommandEqual("whois"))
	bh.HandleMessage(HandleFunfact, th.Or(th.CommandEqual("funfact"), th.CommandEqual("fact")))
	bh.HandleMessage(HandlePing, th.CommandEqual("ping"))
	bh.HandleMessage(HandleDefault, th.AnyMessage())
}
