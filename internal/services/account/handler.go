package account

import (
	e "binance/internal/errors"
	u "binance/internal/utils"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
)

type Handler struct {
	service Service
	logger  *slog.Logger
}

func NewHandler(svc Service, l *slog.Logger) *Handler {
	return &Handler{
		service: svc,
		logger:  l,
	}
}

func (h *Handler) GetProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	telegramID, err := strconv.ParseInt(r.PathValue("telegramID"), 10, 64)
	if err != nil || telegramID <= 0 {
		h.logger.WarnContext(ctx, "invalid telegramID", "error", err)
		u.WriteError(w, http.StatusBadRequest, "invalid telegram ID")
		return
	}

	profile, err := h.service.GetProfile(ctx, telegramID)
	if err != nil {
		status, msg := e.ErrorToHTTP(err)

		h.logger.ErrorContext(ctx, "error during GetProfile", "error", err, "status", status)

		u.WriteError(w, status, msg)
		return
	}

	h.logger.InfoContext(ctx, "got profile successfully")
	u.WriteJSON(w, http.StatusOK, profile)
}

func (h *Handler) GetBalances(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	telegramID, err := strconv.ParseInt(r.PathValue("telegramID"), 10, 64)
	if err != nil || telegramID <= 0 {
		h.logger.WarnContext(ctx, "invalid telegramID", "error", err)
		u.WriteError(w, http.StatusBadRequest, "invalid telegram ID")
		return
	}

	balances, err := h.service.GetBalances(ctx, telegramID)
	if err != nil {
		status, msg := e.ErrorToHTTP(err)

		h.logger.WarnContext(ctx, "error during GetBalances", "error", err)

		u.WriteError(w, status, msg)
		return
	}

	h.logger.InfoContext(ctx, "got balances successfully")
	u.WriteJSON(w, http.StatusOK, balances)
}

func (h *Handler) GetBalance(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	telegramID, err := strconv.ParseInt(r.PathValue("telegramID"), 10, 64)
	if err != nil || telegramID <= 0 {
		h.logger.WarnContext(ctx, "invalid telegramID", "error", err)
		u.WriteError(w, http.StatusBadRequest, "invalid telegram ID")
		return
	}

	symbol := r.URL.Query().Get("symbol")
	symbol = strings.ToUpper(strings.TrimSpace(symbol))
	if symbol == "" {
		h.logger.WarnContext(ctx, "symbol is empty")

		u.WriteError(w, http.StatusBadRequest, "symbol is required")
		return
	}

	balance, err := h.service.GetBalance(ctx, telegramID, symbol)
	if err != nil {
		status, msg := e.ErrorToHTTP(err)

		h.logger.ErrorContext(ctx, "error during GetBalance", "error", err)

		u.WriteError(w, status, msg)
		return
	}

	h.logger.InfoContext(ctx, "got balance successfully")
	u.WriteJSON(w, http.StatusOK, balance)
}
