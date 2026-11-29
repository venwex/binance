package binance_credentials

import "github.com/google/uuid"

type SignUpRequest struct {
	TelegramID    int64  `json:"telegram_id"`
	Username      string `json:"username"`
	BinanceAPIKey string `json:"binance_api_key"`
	BinanceSecret string `json:"binance_secret"`
}

type DecryptedCredentials struct {
	UserID        uuid.UUID `json:"user_id"`
	BinanceAPIKey string    `json:"binance_api_key"`
	BinanceSecret string    `json:"binance_secret"`
}

type SignOutRequest struct {
	TelegramID int64  `json:"telegram_id"`
	Username   string `json:"username"`
}

type IdentifyResponse struct {
	UserID        uuid.UUID `json:"user_id"`
	BinanceAPIKey string    `json:"binance_api_key"`
	BinanceSecret string    `json:"binance_secret"`
}
