package price

import (
	client "github.com/binance/binance-connector-go/clients/spot"
	"github.com/binance/binance-connector-go/common/v2/common"
)

func NewAPIConfig() *common.ConfigurationRestAPI {
	return common.NewConfigurationRestAPI(
		common.WithBasePath(common.SpotRestApiProdUrl),
	)
}

func NewBinanceClient(cfg *common.ConfigurationRestAPI) *client.BinanceSpotClient {
	return client.NewBinanceSpotClient(
		client.WithRestAPI(cfg),
	)
}
