package price

import (
	e "binance/internal/errors"
	u "binance/internal/utils"
	"log/slog"
	"net/http"
	"strings"
)

type Handler struct {
	client *Client
	logger *slog.Logger
}

func NewHandler(client *Client, l *slog.Logger) *Handler {
	return &Handler{
		client: client,
		logger: l,
	}
}

func (h *Handler) GetPrices(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	symbolsParam := r.URL.Query().Get("symbols")

	var symbols []string
	if symbolsParam != "" {
		symbols = strings.Split(symbolsParam, ",") // при получении цен указываем нужные цифровые валюты через запятую: BTCUSDT, ETHUSDT
	} else {
		symbols = []string{"BTCUSDT"} // in case if no symbol is provided we'll get BTC, если не указать будет большой ответ
	}

	prices, err := h.client.GetPrices(ctx, symbols...)
	if err != nil {
		status, msg := e.ErrorToHTTP(err)

		h.logger.ErrorContext(ctx, "error during GetPrices", "error", err, "status", status)

		u.WriteError(w, status, msg)
		return
	}

	h.logger.InfoContext(ctx, "got prices successfully", "symbols", symbols)
	u.WriteJSON(w, http.StatusOK, prices)
}

func (h *Handler) GetPrice(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	symbol := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("symbol")))
	if symbol == "" {
		h.logger.WarnContext(ctx, "symbol is empty")

		u.WriteError(w, http.StatusBadRequest, "error symbol is required")
		return
	}

	price, err := h.client.GetPrice(ctx, symbol)
	if err != nil {
		status, msg := e.ErrorToHTTP(err)

		h.logger.ErrorContext(ctx, "error during GetPrice", "error", err, "status", status)

		u.WriteError(w, status, msg)
		return
	}

	h.logger.InfoContext(ctx, "got price successfully", "symbol", symbol, "price", price)
	u.WriteJSON(w, http.StatusOK, price)
}
