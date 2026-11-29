package main

import (
	"binance/internal/logger"
	"binance/internal/middleware"
	"binance/internal/services/trading"
	"log"
	"net/http"
	"os"
)

func main() {
	storedHash := os.Getenv("SERVICE_AUTH_TOKEN_HASH")
	if storedHash == "" {
		log.Fatal("SERVICE_AUTH_TOKEN_HASH environment variable not set")
	}

	baseURL := os.Getenv("IDENTITY_SERVICE_URL")
	if baseURL == "" {
		log.Fatal("IDENTITwY_SERVICE_URL environment variable not set")
	}

	authToken := os.Getenv("SERVICE_AUTH_TOKEN")
	if authToken == "" {
		log.Fatal("SERVICE_AUTH_TOKEN environment variable not set")
	}

	l := logger.New()

	service := trading.NewService(baseURL, authToken)
	handler := trading.NewHandler(service, l)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /buy/{telegramID}", handler.Buy)
	mux.HandleFunc("POST /sell/{telegramID}", handler.Sell)

	log.Fatal(http.ListenAndServe(":8082", middleware.AuthMiddleware(storedHash)(mux)))
}
