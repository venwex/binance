package account

import "github.com/google/uuid"

type Profile struct {
	CanTrade    bool      `json:"canTrade"`    // можно ли торговать этим ключом (может быть false, если аккаунт заблокирован)
	CanWithdraw bool      `json:"canWithdraw"` // на всякий случай можно ли
	CanDeposit  bool      `json:"canDeposit"`
	AccountType string    `json:"accountType"` // spot
	Balances    []Balance `json:"balances"`    // баланс
	UpdateTime  int64     `json:"updateTime"`  // когда баланс последний раз менялся

	MakerCommission int `json:"makerCommission"` // комиссия
	TakerCommission int `json:"takerCommission"`
}

type Balance struct {
	Asset  string `json:"asset"` // "BTC", "USDT"
	Free   string `json:"free"`
	Locked string `json:"locked"`
}

type IdentifyResponse struct {
	UserID        uuid.UUID `json:"user_id"`
	BinanceAPIKey string    `json:"binance_api_key"`
	BinanceSecret string    `json:"binance_secret"`
}
