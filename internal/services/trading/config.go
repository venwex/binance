package trading

import (
	"os"

	client "github.com/binance/binance-connector-go/clients/spot"
	"github.com/binance/binance-connector-go/common/v2/common"
)

func NewAPIConfig() *common.ConfigurationRestAPI {
	return common.NewConfigurationRestAPI(
		common.WithBasePath(common.SpotRestApiProdUrl),
		common.WithApiKey(os.Getenv("BINANCE_API_KEY")),
		common.WithApiSecret(os.Getenv("BINANCE_SECRET")),
	)
}

func NewBinanceClient(cfg *common.ConfigurationRestAPI) *client.BinanceSpotClient {
	return client.NewBinanceSpotClient(
		client.WithRestAPI(cfg),
	)
}
