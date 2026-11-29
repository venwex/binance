package trading

import (
	e "binance/internal/errors"
	"context"
	"encoding/json"
	"fmt"
	"math"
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

func (c *Client) Buy(ctx context.Context, symbol string, quoteAmount string) (*OrderResponse, error) {
	quoteAmountFloat, err := strconv.ParseFloat(quoteAmount, 64)
	if err != nil || quoteAmountFloat <= 0 ||
		math.IsNaN(quoteAmountFloat) || math.IsInf(quoteAmountFloat, 0) {
		return nil, fmt.Errorf("%w: amount %q", e.ErrInvalidOrderNumber, quoteAmount)
	}

	resp, err := c.binanceClient.RestApi.TradeAPI.
		NewOrder(ctx).
		Symbol(symbol).
		Side("BUY").
		Type("MARKET").
		QuoteOrderQty(quoteAmountFloat).
		Execute()
	if err != nil {
		return nil, e.MapBinanceError(err)
	}

	b, err := json.Marshal(resp.Data)
	if err != nil {
		return nil, fmt.Errorf("error marshalling response: %w", err)
	}

	var data OrderResponse
	if err := json.Unmarshal(b, &data); err != nil {
		return nil, fmt.Errorf("error unmarshalling response: %w", err)
	}

	return &data, nil
}

func (c *Client) Sell(ctx context.Context, symbol string, quantity string) (*OrderResponse, error) {
	quoteQuantityFloat, err := strconv.ParseFloat(quantity, 64)
	if err != nil || quoteQuantityFloat <= 0 ||
		math.IsNaN(quoteQuantityFloat) || math.IsInf(quoteQuantityFloat, 0) {
		return nil, fmt.Errorf("%w: quantity %q", e.ErrInvalidOrderNumber, quantity)
	}

	resp, err := c.binanceClient.RestApi.TradeAPI.
		NewOrder(ctx).
		Symbol(symbol).
		Side("SELL").
		Type("MARKET").
		Quantity(quoteQuantityFloat).
		Execute()
	if err != nil {
		return nil, e.MapBinanceError(err)
	}

	b, err := json.Marshal(resp.Data)
	if err != nil {
		return nil, fmt.Errorf("error marshalling response: %w", err)
	}

	var data OrderResponse
	if err := json.Unmarshal(b, &data); err != nil {
		return nil, fmt.Errorf("error unmarshalling response: %w", err)
	}

	return &data, nil
}
