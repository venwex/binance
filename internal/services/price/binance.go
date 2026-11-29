package price

import (
	e "binance/internal/errors"
	"context"
	"encoding/json"
	"fmt"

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

func (c *Client) GetPrices(ctx context.Context, symbols ...string) ([]Price, error) {
	req := c.binanceClient.RestApi.MarketAPI.TickerPrice(ctx)

	if len(symbols) > 0 {
		req = req.Symbols(symbols)
	}

	resp, err := req.Execute()
	if err != nil {
		return nil, e.MapBinanceError(err)
	}

	b, err := json.Marshal(resp.Data)
	if err != nil {
		return nil, fmt.Errorf("error marshalling data: %w", err)
	}

	var data PricesResponse
	if err := json.Unmarshal(b, &data); err != nil {
		return nil, fmt.Errorf("error unmarshalling data: %w", err)
	}

	return data.Items, nil
}

func (c *Client) GetPrice(ctx context.Context, symbol string) (*Price, error) {
	resp, err := c.binanceClient.RestApi.MarketAPI.TickerPrice(ctx).Symbol(symbol).Execute()
	if err != nil {
		return nil, e.MapBinanceError(err)
	}

	b, err := json.Marshal(resp.Data)
	if err != nil {
		return nil, fmt.Errorf("error marshalling data: %w", err)
	}

	var data Price
	if err := json.Unmarshal(b, &data); err != nil {
		return nil, fmt.Errorf("error unmarshalling data: %w", err)
	}

	return &data, nil
}
