package client

import (
	"binance/internal/utils"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type TradingClient struct {
	baseURL   string
	client    *http.Client
	authToken string
}

func NewTradingClient(baseURL string, authToken string) *TradingClient {
	return &TradingClient{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
		authToken: authToken,
	}
}

type BuyRequest struct {
	Symbol string `json:"symbol"`
	Amount string `json:"amount"`
}

type SellRequest struct {
	Symbol   string `json:"symbol"`
	Quantity string `json:"quantity"`
}

type OrderResponse struct {
	Symbol      string `json:"symbol"`
	OrderID     int64  `json:"orderId"`
	Type        string `json:"type"`
	Price       string `json:"price"`
	Status      string `json:"status"`
	Side        string `json:"side"`
	ExecutedQty string `json:"executedQty"`
}

func (t *TradingClient) Buy(ctx context.Context, telegramID int64, symbol string, amount string) (*OrderResponse, error) {
	body, err := json.Marshal(&BuyRequest{
		Symbol: symbol,
		Amount: amount,
	})
	if err != nil {
		return nil, err
	}

	u := fmt.Sprintf("%s/buy/%v", t.baseURL, telegramID)
	req, err := http.NewRequestWithContext(ctx, "POST", u, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+t.authToken)

	resp, err := t.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if err := utils.CheckStatus(resp, http.StatusCreated); err != nil {
		return nil, err
	}

	var orderResponse OrderResponse
	if err := json.NewDecoder(resp.Body).Decode(&orderResponse); err != nil {
		return nil, err
	}

	return &orderResponse, nil
}

func (t *TradingClient) Sell(ctx context.Context, telegramID int64, symbol string, quantity string) (*OrderResponse, error) {
	body, err := json.Marshal(&SellRequest{
		Symbol:   symbol,
		Quantity: quantity,
	})
	if err != nil {
		return nil, err
	}

	u := fmt.Sprintf("%s/sell/%v", t.baseURL, telegramID)
	req, err := http.NewRequestWithContext(ctx, "POST", u, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+t.authToken)

	resp, err := t.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if err := utils.CheckStatus(resp, http.StatusCreated); err != nil {
		return nil, err
	}

	var orderResponse OrderResponse
	if err := json.NewDecoder(resp.Body).Decode(&orderResponse); err != nil {
		return nil, err
	}

	return &orderResponse, nil
}
