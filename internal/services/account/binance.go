package account

import (
	e "binance/internal/errors"
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	client "github.com/binance/binance-connector-go/clients/spot"
)

type Client struct {
	binanceClient *client.BinanceSpotClient
}

func NewClient(bc *client.BinanceSpotClient) *Client {
	return &Client{
		binanceClient: bc,
	}
}

func (c *Client) GetProfile(ctx context.Context) (*Profile, error) {
	resp, err := c.binanceClient.RestApi.AccountAPI.GetAccount(ctx).Execute()
	if err != nil {
		return nil, e.MapBinanceError(err)
	}

	b, err := json.Marshal(resp.Data)
	if err != nil {
		return nil, fmt.Errorf("error marshalling response: %w", err)
	}

	var data Profile
	err = json.Unmarshal(b, &data)
	if err != nil {
		return nil, fmt.Errorf("error unmarshalling response: %w", err)
	}

	return &data, nil
}

func (c *Client) GetBalances(ctx context.Context) ([]Balance, error) {
	profile, err := c.GetProfile(ctx)
	if err != nil {
		return nil, err
	}

	//var balances []Balance
	//for _, b := range profile.Balances {
	//	balances = append(balances, b)
	//}
	balances := filterNonZeroBalances(profile)

	return balances, nil
}

func (c *Client) GetBalance(ctx context.Context, symbol string) (*Balance, error) {
	profile, err := c.GetProfile(ctx)
	if err != nil {
		return nil, err
	}

	balance := findBalance(profile, symbol)
	if balance == nil {
		return nil, fmt.Errorf("%w: %s", e.ErrBalanceNotFound, symbol)
	}

	return balance, nil
}

func filterNonZeroBalances(profile *Profile) []Balance {
	var result []Balance
	for _, b := range profile.Balances {
		free, _ := strconv.ParseFloat(b.Free, 64)
		locked, _ := strconv.ParseFloat(b.Locked, 64)
		if free > 0 || locked > 0 {
			result = append(result, b)
		}
	}

	return result
}

func findBalance(profile *Profile, symbol string) *Balance {
	for i := range profile.Balances {
		if profile.Balances[i].Asset == symbol {
			return &profile.Balances[i]
		}
	}

	return nil
}
