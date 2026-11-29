package trading

import (
	e "binance/internal/errors"
	u "binance/internal/utils"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
)

type Handler struct {
	logger  *slog.Logger
	service Service
}

func NewHandler(svc Service, l *slog.Logger) *Handler {
	return &Handler{
		service: svc,
		logger:  l,
	}
}

func (h *Handler) Buy(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	telegramID, err := strconv.ParseInt(r.PathValue("telegramID"), 10, 64)
	if err != nil || telegramID <= 0 {
		h.logger.WarnContext(ctx, "invalid telegramID", "error", err)
		u.WriteError(w, http.StatusBadRequest, "invalid telegram ID")
		return
	}

	var req BuyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.WarnContext(ctx, "error decoding request body", "error", err)

		u.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Symbol == "" || req.Amount == "" {
		h.logger.WarnContext(ctx, "symbol and amount are required")

		u.WriteError(w, http.StatusBadRequest, "symbol and amount are required")
		return
	}

	order, err := h.service.Buy(ctx, telegramID, req.Symbol, req.Amount)
	if err != nil {
		status, msg := e.ErrorToHTTP(err)

		h.logger.ErrorContext(ctx, "error during Buy", "error", err)

		u.WriteError(w, status, msg)
		return
	}

	h.logger.InfoContext(ctx, "bought successfully")
	u.WriteJSON(w, http.StatusCreated, order)
}

func (h *Handler) Sell(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	telegramID, err := strconv.ParseInt(r.PathValue("telegramID"), 10, 64)
	if err != nil || telegramID <= 0 {
		h.logger.WarnContext(ctx, "invalid telegramID", "error", err)
		u.WriteError(w, http.StatusBadRequest, "invalid telegram ID")
		return
	}

	var req SellRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.WarnContext(ctx, "error decoding request body", "error", err)

		u.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Symbol == "" || req.Quantity == "" {
		h.logger.WarnContext(ctx, "symbol and quantity are required")

		u.WriteError(w, http.StatusBadRequest, "symbol and quantity are required")
		return
	}

	order, err := h.service.Sell(ctx, telegramID, req.Symbol, req.Quantity)
	if err != nil {
		status, msg := e.ErrorToHTTP(err)

		h.logger.ErrorContext(ctx, "error during Sell", "error", err)

		u.WriteError(w, status, msg)
		return
	}

	h.logger.InfoContext(ctx, "sold successfully")
	u.WriteJSON(w, http.StatusCreated, order)
}
