package binance_credentials

import (
	e "binance/internal/errors"
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type Service interface {
	SignUp(ctx context.Context, req *SignUpRequest) error
	SignOut(ctx context.Context, telegramID int64) error
	GetBinanceCredentials(ctx context.Context, telegramID int64) (*DecryptedCredentials, error)
}

type service struct {
	repo  Repository
	crypt *Cryptor
}

func NewService(r Repository, c *Cryptor) Service {
	return &service{
		repo:  r,
		crypt: c,
	}
}

func (s *service) SignUp(ctx context.Context, req *SignUpRequest) error {
	userID := uuid.New()

	if req.TelegramID <= 0 {
		return e.ErrInvalidTelegramID
	}
	if strings.TrimSpace(req.BinanceAPIKey) == "" {
		return e.ErrInvalidBinanceAPIKey
	}
	if strings.TrimSpace(req.BinanceSecret) == "" {
		return e.ErrInvalidBinanceSecret
	}

	user := &User{
		ID:         userID,
		TelegramID: req.TelegramID,
		Username:   req.Username,
	}

	// encrypt and decrypt user sensitive data and proper data typing
	bc := &BinanceCredentials{
		UserID: userID,
		APIKey: s.crypt.Encrypt(req.BinanceAPIKey),
		Secret: s.crypt.Encrypt(req.BinanceSecret),
	}

	return s.repo.SignUp(ctx, user, bc)
}

func (s *service) SignOut(ctx context.Context, telegramID int64) error {
	if telegramID <= 0 {
		return e.ErrInvalidTelegramID
	}

	return s.repo.SignOut(ctx, telegramID)
}

func (s *service) GetBinanceCredentials(ctx context.Context, telegramID int64) (*DecryptedCredentials, error) {
	bc, err := s.repo.GetUser(ctx, telegramID)
	if err != nil {
		return nil, err
	}

	apiKey, err := s.crypt.Decrypt(bc.APIKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt api key: %w", err)
	}

	secret, err := s.crypt.Decrypt(bc.Secret)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt secret: %w", err)
	}

	dc := &DecryptedCredentials{
		UserID:        bc.UserID,
		BinanceAPIKey: apiKey,
		BinanceSecret: secret,
	}

	return dc, nil
}
