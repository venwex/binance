package main

import (
	"binance/internal/logger"
	"binance/internal/middleware"
	"binance/internal/services/price"
	"log"
	"net/http"
	"os"
)

func main() {
	storedHash := os.Getenv("SERVICE_AUTH_TOKEN_HASH")
	if storedHash == "" {
		log.Fatal("SERVICE_AUTH_TOKEN_HASH env variable not set")
	}

	l := logger.New()

	cfg := price.NewAPIConfig()
	binanceClient := price.NewBinanceClient(cfg)

	client := price.NewClient(binanceClient)
	handler := price.NewHandler(client, l)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /prices", handler.GetPrices)
	mux.HandleFunc("GET /price", handler.GetPrice)

	log.Fatal(http.ListenAndServe(":8081", middleware.AuthMiddleware(storedHash)(mux)))
}
