package trading

import (
	e "binance/internal/errors"
	"binance/internal/utils"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	client "github.com/binance/binance-connector-go/clients/spot"
	"github.com/binance/binance-connector-go/common/v2/common"
)

type Service interface {
	GetBinanceClient(ctx context.Context, telegramID int64) (*client.BinanceSpotClient, error)
	Buy(ctx context.Context, telegramId int64, symbol string, quoteAmount string) (*OrderResponse, error)
	Sell(ctx context.Context, telegramID int64, symbol string, quantity string) (*OrderResponse, error)
}

type service struct {
	baseURL   string
	authToken string
	client    *http.Client
}

func NewService(baseURL string, authToken string) Service {
	return &service{
		baseURL:   baseURL,
		authToken: authToken,
		client: &http.Client{
			Timeout: time.Second * 5,
		},
	}
}

func (s *service) GetBinanceClient(ctx context.Context, telegramID int64) (*client.BinanceSpotClient, error) {
	if telegramID <= 0 {
		return nil, e.ErrInvalidTelegramID
	}

	u := fmt.Sprintf("%s%s/%v", s.baseURL, "/identify", telegramID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+s.authToken)

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, e.ErrUserNotFound
	}

	if err := utils.CheckStatus(resp, http.StatusOK); err != nil {
		return nil, fmt.Errorf("get user credentials: %w", err)
	}

	var identifyResponse IdentifyResponse
	if err := json.NewDecoder(resp.Body).Decode(&identifyResponse); err != nil {
		return nil, err
	}

	if len(strings.TrimSpace(identifyResponse.BinanceAPIKey)) == 0 {
		return nil, e.ErrInvalidBinanceAPIKey
	}

	if len(strings.TrimSpace(identifyResponse.BinanceSecret)) == 0 {
		return nil, e.ErrInvalidBinanceSecret
	}

	cfg := common.NewConfigurationRestAPI(
		common.WithBasePath(common.SpotRestApiProdUrl),
		common.WithApiKey(identifyResponse.BinanceAPIKey),
		common.WithApiSecret(identifyResponse.BinanceSecret),
	)

	return client.NewBinanceSpotClient(client.WithRestAPI(cfg)), nil
}

func (s *service) Buy(ctx context.Context, telegramId int64, symbol string, quoteAmount string) (*OrderResponse, error) {
	sdkClient, err := s.GetBinanceClient(ctx, telegramId)
	if err != nil {
		return nil, err
	}

	return NewClient(sdkClient).Buy(ctx, symbol, quoteAmount)
}

func (s *service) Sell(ctx context.Context, telegramID int64, symbol string, quantity string) (*OrderResponse, error) {
	sdkClient, err := s.GetBinanceClient(ctx, telegramID)
	if err != nil {
		return nil, err
	}

	return NewClient(sdkClient).Sell(ctx, symbol, quantity)
}
