package price

import "github.com/google/uuid"

type PricesResponse struct {
	Items []Price `json:"items"`
}

type Price struct {
	Symbol string `json:"symbol"`
	Price  string `json:"price"`
}

type IdentifyResponse struct {
	UserID        uuid.UUID `json:"user_id"`
	BinanceAPIKey string    `json:"binance_api_key"`
	BinanceSecret string    `json:"binance_secret"`
}
