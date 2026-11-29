package binance_credentials

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID         uuid.UUID  `json:"id"`
	TelegramID int64      `json:"telegram_id"`
	Username   string     `json:"username"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	DeletedAt  *time.Time `json:"deleted_at"`
}

type BinanceCredentials struct {
	UserID    uuid.UUID  `json:"user_id"`
	APIKey    []byte     `json:"api_key"`
	Secret    []byte     `json:"secret"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}

type TelegramUser struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}
