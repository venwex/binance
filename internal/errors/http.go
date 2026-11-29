package apperrors

import (
	"context"
	"errors"
	"net/http"
)

func ErrorToHTTP(err error) (int, string) {
	if err == nil {
		return http.StatusOK, ""
	}

	switch {
	case errors.Is(err, ErrBalanceNotFound):
		return http.StatusNotFound, "balance not found"

	case errors.Is(err, ErrUserNotFound):
		return http.StatusNotFound, "user not found"

	case errors.Is(err, ErrInvalidOrderNumber):
		return http.StatusBadRequest, "invalid order number"

	case errors.Is(err, ErrInvalidBinanceAPIKey):
		return http.StatusBadGateway, "invalid binance api key"

	case errors.Is(err, ErrInvalidBinanceSecret):
		return http.StatusBadGateway, "invalid binance secret"

	case errors.Is(err, context.DeadlineExceeded):
		return http.StatusGatewayTimeout, "request timed out"

	case errors.Is(err, ErrBinanceAuth):
		return http.StatusBadGateway, "cannot authenticate with Binance"

	case errors.Is(err, ErrBinanceForbidden):
		return http.StatusBadGateway, "Binance denied the request"

	case errors.Is(err, ErrBinanceInvalidTimestamp):
		return http.StatusInternalServerError, "invalid timestamp in Binance request"

	case errors.Is(err, ErrBinanceTooManyRequests):
		return http.StatusServiceUnavailable, "Binance is temporarily unavailable"

	case errors.Is(err, ErrBinanceNetwork):
		return http.StatusBadGateway, "cannot reach Binance"

	case errors.Is(err, ErrBinanceRejected):
		return http.StatusUnprocessableEntity, "request rejected by Binance"

	case errors.Is(err, ErrBinanceNotFound):
		return http.StatusBadGateway, "Binance resource not found"

	case errors.Is(err, ErrBadGateway),
		errors.Is(err, ErrBinanceError):
		return http.StatusBadGateway, "Binance request failed"

	default:
		return http.StatusInternalServerError, "internal server error"
	}
}
