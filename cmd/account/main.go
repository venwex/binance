package main

import (
	"binance/internal/logger"
	"binance/internal/middleware"
	account "binance/internal/services/account"
	"log"
	"net/http"
	"os"
)

func main() {
	l := logger.New()

	storedHash := os.Getenv("SERVICE_AUTH_TOKEN_HASH")
	if storedHash == "" {
		log.Fatal("SERVICE_AUTH_TOKEN_HASH env variable not set")
	}

	baseURL := os.Getenv("IDENTITY_SERVICE_URL")
	if baseURL == "" {
		log.Fatal("IDENTITY_SERVICE_URL env variable not set")
	}

	authToken := os.Getenv("SERVICE_AUTH_TOKEN")
	if authToken == "" {
		log.Fatal("SERVICE_AUTH_TOKEN env variable not set")
	}

	svc := account.NewService(baseURL, authToken)
	handler := account.NewHandler(svc, l) // for interacting with account service

	mux := http.NewServeMux()
	mux.HandleFunc("GET /profile/{telegramID}", handler.GetProfile)
	mux.HandleFunc("GET /balances/{telegramID}", handler.GetBalances)
	mux.HandleFunc("GET /balance/{telegramID}", handler.GetBalance)

	log.Fatal(http.ListenAndServe(":8080", middleware.AuthMiddleware(storedHash)(mux)))
}
