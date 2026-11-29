package apperrors

import (
	"errors"
	"fmt"

	"github.com/binance/binance-connector-go/common/v2/common"
)

// service errors
var (
	// service error
	ErrBalanceNotFound    = errors.New("balance not found")
	ErrInvalidOrderNumber = errors.New("invalid order number")

	ErrUserNotFound         = errors.New("user not found")
	ErrInvalidTelegramID    = errors.New("invalid telegram ID")
	ErrInvalidBinanceAPIKey = errors.New("invalid binance api key")
	ErrInvalidBinanceSecret = errors.New("invalid binance secret")
	ErrUserAlreadyExists    = errors.New("user already exists")
)

// binance errors
var (
	ErrBinanceAuth            = errors.New("binance: authorization error")
	ErrBinanceForbidden       = errors.New("binance: forbidden")
	ErrBinanceTooManyRequests = errors.New("binance: too many requests")
	ErrBinanceNetwork         = errors.New("binance: network error")
	ErrBinanceNotFound        = errors.New("binance: not found")
	ErrBinanceError           = errors.New("binance: error")

	ErrBinanceInvalidTimestamp = errors.New("binance: invalid timestamp") // different timezones on pc and binance
	ErrBinanceRejected         = errors.New("binance: unprocessable entity")
	ErrBadGateway              = errors.New("binance: bad gateway")
)

func MapBinanceError(err error) error {
	if err == nil {
		return nil
	}

	var auth *common.UnauthorizedError
	var limit *common.TooManyRequestsError
	var forbidden *common.ForbiddenError
	var rateLimitBan *common.RateLimitBanError
	var network *common.NetworkError
	var notFound *common.NotFoundError

	switch {
	case errors.As(err, &auth):
		return fmt.Errorf("%w: %w", ErrBinanceAuth, err)
	case errors.As(err, &limit):
		return fmt.Errorf("%w: %w", ErrBinanceTooManyRequests, err)
	case errors.As(err, &forbidden):
		return fmt.Errorf("%w: %w", ErrBinanceForbidden, err)
	case errors.As(err, &rateLimitBan):
		return fmt.Errorf("%w: %w", ErrBinanceTooManyRequests, err)
	case errors.As(err, &network):
		return fmt.Errorf("%w: %w", ErrBinanceNetwork, err)
	case errors.As(err, &notFound):
		return fmt.Errorf("%w: %w", ErrBinanceNotFound, err)
	default:
		return fmt.Errorf("%w: %w", ErrBinanceError, err)
	}
}

//func MapBinanceError(err *binanceapi.BinanceError) error {
//	if err == nil {
//		return nil
//	}
//
//	var mapped error
//
//	switch err.Code {
//	case -2015, -2014, -1022:
//		mapped = ErrBinanceAuth
//	case -1021:
//		mapped = ErrBinanceInvalidTimestamp
//	case -1003:
//		mapped = ErrBinanceTooManyRequests
//	case -2010, -2011:
//		mapped = ErrBinanceRejected
//	case -2013:
//		mapped = ErrBinanceNotFound
//	default:
//		mapped = ErrBinanceError
//	}
//
//	return fmt.Errorf("%w: %w", mapped, err)
//}

//func MapBinanceError(err error) error {
//	if err == nil {
//		return nil
//	}
//
//	if _, ok := errors.AsType[*common.UnauthorizedError](err); ok {
//		return fmt.Errorf("%w: %w", ErrBinanceAuth, err)
//	}
//
//	if _, ok := errors.AsType[*common.TooManyRequestsError](err); ok {
//		return fmt.Errorf("%w: %w", ErrBinanceTooManyRequests, err)
//	}
//
//	return fmt.Errorf("%w: %w", ErrBinanceError, err)
//}
