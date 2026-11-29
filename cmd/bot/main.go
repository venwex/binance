package main

import (
	"binance/internal/services/bot"
	"binance/internal/services/bot/client"
	"log"
	"os"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	tgToken := os.Getenv("TELEGRAM_TOKEN")
	if tgToken == "" {
		log.Fatal("TELEGRAM_TOKEN environment variable is missing")
	}

	bot, err := tgbotapi.NewBotAPI(tgToken)
	if err != nil {
		log.Fatalf("Failed to connect to telegram bot: %s", err)
	}

	accountURL := os.Getenv("ACCOUNT_SERVICE_URL")
	if accountURL == "" {
		log.Fatal("account URL environment variable is missing")
	}

	priceURL := os.Getenv("PRICE_SERVICE_URL")
	if priceURL == "" {
		log.Fatal("price URL environment variable is missing")
	}

	tradingURL := os.Getenv("TRADING_SERVICE_URL")
	if tradingURL == "" {
		log.Fatal("trading URL environment variable is missing")
	}

	authToken := os.Getenv("SERVICE_AUTH_TOKEN")
	if authToken == "" {
		log.Fatal("service auth token environment variable is missing")
	}

	accountClient := client.NewAccountClient(accountURL, authToken)
	priceClient := client.NewPriceClient(priceURL, authToken)
	tradingClient := client.NewTradingClient(tradingURL, authToken)

	handler := tgbot.NewHandler(bot, accountClient, priceClient, tradingClient)

	bot.Debug = false

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	log.Printf("bot is now running.  Press CTRL-C to exit.")

	for update := range updates {
		if update.Message == nil {
			continue
		}

		log.Printf("[%s]", update.Message.From.UserName)

		handler.Handle(update.Message)
	}
}
