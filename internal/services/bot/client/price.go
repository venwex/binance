package client

import (
	"binance/internal/utils"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type PriceClient struct {
	baseURL   string
	client    *http.Client
	authToken string
}

func NewPriceClient(baseURL string, authToken string) *PriceClient {
	return &PriceClient{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
		authToken: authToken,
	}
}

type PriceResponse struct {
	Symbol string `json:"symbol"`
	Price  string `json:"price"`
}

func (c *PriceClient) GetPrice(ctx context.Context, symbol string) (*PriceResponse, error) {
	u := fmt.Sprintf("%s/price?symbol=%s", c.baseURL, url.QueryEscape(symbol))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.authToken)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if err := utils.CheckStatus(resp, http.StatusOK); err != nil {
		return nil, err
	}

	var price PriceResponse
	if err := json.NewDecoder(resp.Body).Decode(&price); err != nil {
		return nil, err
	}

	return &price, nil
}

func (c *PriceClient) GetPrices(ctx context.Context, symbols []string) ([]PriceResponse, error) {
	u := fmt.Sprintf("%s/prices?symbols=%s", c.baseURL, url.QueryEscape(strings.Join(symbols, ",")))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.authToken)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if err := utils.CheckStatus(resp, http.StatusOK); err != nil {
		return nil, err
	}

	var prices []PriceResponse
	if err := json.NewDecoder(resp.Body).Decode(&prices); err != nil {
		return nil, err
	}

	return prices, nil
}
