package client

import (
	"binance/internal/utils"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type AccountClient struct {
	baseURL   string
	client    *http.Client
	authToken string
}

func NewAccountClient(baseURL string, authToken string) *AccountClient {
	return &AccountClient{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
		authToken: authToken,
	}
}

type ProfileResponse struct { // можно дополнить поля структуры
	CanTrade    bool              `json:"canTrade"`
	AccountType string            `json:"accountType"`
	Balances    []BalanceResponse `json:"balances"`
}

type BalanceResponse struct {
	Asset  string `json:"asset"`
	Free   string `json:"free"`
	Locked string `json:"locked"`
}

func (c *AccountClient) GetProfile(ctx context.Context, telegramID int64) (*ProfileResponse, error) {
	u := fmt.Sprintf("%s%s/%v", c.baseURL, "/profile", telegramID)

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

	var profile ProfileResponse
	if err := json.NewDecoder(resp.Body).Decode(&profile); err != nil {
		return nil, err
	}

	return &profile, nil
}

func (c *AccountClient) GetBalance(ctx context.Context, symbol string, telegramId int64) (*BalanceResponse, error) {
	u := fmt.Sprintf("%s/balance/%v?symbol=%s", c.baseURL, telegramId, url.QueryEscape(symbol))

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

	var balance BalanceResponse
	if err := json.NewDecoder(resp.Body).Decode(&balance); err != nil {
		return nil, err
	}

	return &balance, nil
}

func (c *AccountClient) GetBalances(ctx context.Context, telegramID int64) ([]BalanceResponse, error) {
	u := fmt.Sprintf("%s/balances/%v", c.baseURL, telegramID)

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

	var balances []BalanceResponse
	if err := json.NewDecoder(resp.Body).Decode(&balances); err != nil {
		return nil, err
	}

	return balances, nil
}
