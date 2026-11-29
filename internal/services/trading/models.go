package trading

import "github.com/google/uuid"

type BuyRequest struct {
	Symbol string `json:"symbol"`
	Amount string `json:"amount"`
}

type SellRequest struct {
	Symbol   string `json:"symbol"`
	Quantity string `json:"quantity"`
}

type OrderResponse struct {
	Symbol              string `json:"symbol"`
	OrderID             int64  `json:"orderId"`
	ClientOrderID       string `json:"clientOrderId"`
	TransactTime        int64  `json:"transactTime"`
	Price               string `json:"price"`
	OrigQty             string `json:"origQty"`
	ExecutedQty         string `json:"executedQty"`
	CummulativeQuoteQty string `json:"cummulativeQuoteQty"`
	Status              string `json:"status"`
	Type                string `json:"type"`
	Side                string `json:"side"`
}

type IdentifyResponse struct {
	UserID        uuid.UUID `json:"user_id"`
	BinanceAPIKey string    `json:"binance_api_key"`
	BinanceSecret string    `json:"binance_secret"`
}
