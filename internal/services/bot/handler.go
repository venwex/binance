package tgbot

import (
	"binance/internal/services/bot/client"
	"context"
	"fmt"
	"log"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Handler struct {
	bot           *tgbotapi.BotAPI
	accountClient *client.AccountClient
	priceClient   *client.PriceClient
	tradingClient *client.TradingClient
}

func NewHandler(bot *tgbotapi.BotAPI,
	accountClient *client.AccountClient,
	priceClient *client.PriceClient,
	tradingClient *client.TradingClient,
) *Handler {

	return &Handler{
		bot:           bot,
		accountClient: accountClient,
		priceClient:   priceClient,
		tradingClient: tradingClient,
	}
}

func (h *Handler) Handle(message *tgbotapi.Message) {
	if message == nil {
		return
	}

	switch message.Command() {

	case "start":
		h.handleStart(message)

	case "profile":
		h.handleProfile(message)

	case "balance":
		h.handleBalance(message)

	case "balances":
		h.handleBalances(message)

	case "price":
		h.handlePrice(message)

	case "prices":
		h.handlePrices(message)

	case "buy":
		h.handleBuy(message)

	case "sell":
		h.handleSell(message)

	default:
		h.Send(message.Chat.ID, "command not recognized")
	}
}

func (h *Handler) handleStart(msg *tgbotapi.Message) {
	h.Send(msg.Chat.ID, "bot started")
}

func (h *Handler) handleProfile(msg *tgbotapi.Message) {
	ctx := context.Background()

	telegramID := msg.From.ID

	profile, err := h.accountClient.GetProfile(ctx, telegramID)
	if err != nil {
		h.Send(msg.Chat.ID, "Sorry, there was an error fetching the profile")
		return
	}

	text := fmt.Sprintf(
		"Account: %s\nCan trade: %t",
		profile.AccountType,
		profile.CanTrade,
	)

	h.Send(msg.Chat.ID, text)
}

func (h *Handler) handleBalance(msg *tgbotapi.Message) {
	ctx := context.Background()

	telegramID := msg.From.ID

	symbol := strings.ToUpper(strings.TrimSpace(msg.CommandArguments()))

	balance, err := h.accountClient.GetBalance(ctx, symbol, telegramID)
	if err != nil {
		h.Send(msg.Chat.ID, "Sorry, there was an error fetching the balance")
		return
	}

	text := fmt.Sprintf("Balance for symbol: %v: %s", symbol, balance)

	h.Send(msg.Chat.ID, text)
}

func (h *Handler) handleBalances(msg *tgbotapi.Message) {
	ctx := context.Background()

	telegramID := msg.From.ID

	balances, err := h.accountClient.GetBalances(ctx, telegramID)
	if err != nil {
		h.Send(msg.Chat.ID, "Sorry, there was an error fetching the balances")
		return
	}

	text := fmt.Sprintf(
		"Balances: %q",
		balances,
	)

	h.Send(msg.Chat.ID, text)
}

func (h *Handler) handlePrice(msg *tgbotapi.Message) {
	ctx := context.Background()

	symbol := strings.ToUpper(strings.TrimSpace(msg.CommandArguments()))

	price, err := h.priceClient.GetPrice(ctx, symbol)
	if err != nil {
		h.Send(msg.Chat.ID, "Sorry, there was an error fetching the price")
		return
	}

	text := fmt.Sprintf(
		"Symbol: %s\nPrice: %s",
		price.Symbol,
		price.Price,
	)

	h.Send(msg.Chat.ID, text)
}

func (h *Handler) handlePrices(msg *tgbotapi.Message) {
	ctx := context.Background()

	symbols := strings.Fields(msg.CommandArguments())

	prices, err := h.priceClient.GetPrices(ctx, symbols)
	if err != nil {
		h.Send(msg.Chat.ID, "Sorry, there was an error fetching the prices")
		return
	}

	text := fmt.Sprintf("Prices: %q", prices)

	h.Send(msg.Chat.ID, text)
}

func (h *Handler) handleBuy(msg *tgbotapi.Message) { // buy
	ctx := context.Background()

	args := strings.Fields(msg.CommandArguments())
	if len(args) != 2 { // /buy BTCUSDT 20
		h.Send(msg.Chat.ID, "bad request, incorrect number of arguments")
		return
	}

	symbol := strings.ToUpper(strings.TrimSpace(args[0]))

	amount := args[1]
	if amount == "" {
		h.Send(msg.Chat.ID, "bad request, incorrect amount")
		return
	}

	telegramID := msg.From.ID

	order, err := h.tradingClient.Buy(ctx, telegramID, symbol, amount)
	if err != nil {
		h.Send(msg.Chat.ID, "Sorry, there was an error buying the trading")
		return
	}

	h.Send(
		msg.Chat.ID,
		fmt.Sprintf(
			"BUY %s\nstatus: %s\nexecuted: %s",
			order.Symbol,
			order.Status,
			order.ExecutedQty,
		),
	)
}

func (h *Handler) handleSell(msg *tgbotapi.Message) {
	ctx := context.Background()

	args := strings.Fields(msg.CommandArguments())
	if len(args) != 2 {
		h.Send(msg.Chat.ID, "bad request, incorrect number of arguments")
		return
	}

	symbol := strings.ToUpper(strings.TrimSpace(args[0]))

	quantity := args[1]
	if quantity == "" {
		h.Send(msg.Chat.ID, "bad request, incorrect quantity")
		return
	}

	telegramID := msg.From.ID

	order, err := h.tradingClient.Sell(ctx, telegramID, symbol, quantity)
	if err != nil {
		h.Send(msg.Chat.ID, "Sorry, there was an error selling the trading")
		return
	}

	h.Send(
		msg.Chat.ID,
		fmt.Sprintf(
			"SELL %s\nstatus: %s\nexecuted: %s",
			order.Symbol,
			order.Status,
			order.ExecutedQty,
		),
	)
}

func (h *Handler) Send(id int64, text string) {
	message := tgbotapi.NewMessage(id, text)
	if _, err := h.bot.Send(message); err != nil {
		log.Printf("failed to send Telegram message: %v", err)
	}
}
