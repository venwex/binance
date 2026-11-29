package binance_credentials

import (
	apperrors "binance/internal/errors"
	u "binance/internal/utils"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Handler struct {
	service  Service
	logger   *slog.Logger
	botToken string
}

func NewHandler(svc Service, l *slog.Logger, botToken string) *Handler {
	return &Handler{
		service:  svc,
		logger:   l,
		botToken: botToken,
	}
}

// sign-up юзер регается в наш бот, должен ввести username, binance_api_key and binance_secret thru https

// identify принять запрос от сервиса, должны принять unique auth secret (от сервиса к binance_credentials) и msg.From.ID (id юзера)
// проверить этот auth token валиден и вернуть данные по id юзера (для создания binance client который как раз требует
// binance_api_key and binance_secret для запросов определенного пользователя)

// позже создать кастомные ошибки и исправить ее обработку
func (h *Handler) SignUp(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var body struct {
		InitData      string `json:"init_data"`
		BinanceAPIKey string `json:"binance_api_key"`
		BinanceSecret string `json:"binance_secret"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		u.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	tgUser, err := verifyAndParseInitData(body.InitData, h.botToken)
	if err != nil {
		h.logger.WarnContext(ctx, "invalid Telegram initData", "error", err)
		u.WriteError(w, http.StatusUnauthorized, "invalid Telegram data")
		return
	}

	req := SignUpRequest{
		TelegramID:    tgUser.ID,
		Username:      tgUser.Username,
		BinanceAPIKey: body.BinanceAPIKey,
		BinanceSecret: body.BinanceSecret,
	}

	if err := h.service.SignUp(ctx, &req); err != nil {
		h.logger.ErrorContext(ctx, "error signing up", "error", err)

		switch {
		case errors.Is(err, apperrors.ErrInvalidTelegramID),
			errors.Is(err, apperrors.ErrInvalidBinanceAPIKey),
			errors.Is(err, apperrors.ErrInvalidBinanceSecret):
			u.WriteError(w, http.StatusBadRequest, "error signing up")

		case errors.Is(err, apperrors.ErrUserAlreadyExists):
			u.WriteError(w, http.StatusConflict, "error user already exists")

		default:
			u.WriteError(w, http.StatusInternalServerError, "error signing up")
		}
		return
	}

	h.logger.InfoContext(ctx, "signed up successfully")
	u.WriteJSON(w, http.StatusCreated, "signed up successfully")
}

func (h *Handler) SignOut(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var body struct {
		InitData string `json:"init_data"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		u.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	tgUser, err := verifyAndParseInitData(body.InitData, h.botToken)
	if err != nil {
		h.logger.WarnContext(ctx, "invalid Telegram initData", "error", err)
		u.WriteError(w, http.StatusUnauthorized, "invalid Telegram data")
		return
	}

	if err := h.service.SignOut(ctx, tgUser.ID); err != nil {
		h.logger.ErrorContext(ctx, "error signing out", "error", err)
		if errors.Is(err, apperrors.ErrUserNotFound) {
			u.WriteError(w, http.StatusNotFound, "user not found")
			return
		}
		u.WriteError(w, http.StatusInternalServerError, "error signing out")
		return
	}

	h.logger.InfoContext(ctx, "signed out successfully")
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetBinanceCredentials(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idString := r.PathValue("telegram_id")

	id, err := strconv.ParseInt(idString, 10, 64)
	if err != nil {
		h.logger.WarnContext(ctx, "error converting id to int", "error", err)
		u.WriteError(w, http.StatusBadRequest, "invalid telegram id")
		return
	}

	dc, err := h.service.GetBinanceCredentials(ctx, id)
	if err != nil {
		h.logger.ErrorContext(ctx, "error identifying user", "error", err)

		if errors.Is(err, apperrors.ErrUserNotFound) {
			u.WriteError(w, http.StatusNotFound, "user not found")
			return
		}

		u.WriteError(w, http.StatusInternalServerError, "error identifying user")
		return
	}

	resp := &IdentifyResponse{
		UserID:        dc.UserID,
		BinanceAPIKey: dc.BinanceAPIKey,
		BinanceSecret: dc.BinanceSecret,
	}

	h.logger.InfoContext(ctx, "identified successfully")
	u.WriteJSON(w, http.StatusOK, resp)
}

func verifyAndParseInitData(raw, botToken string) (TelegramUser, error) {
	values, err := url.ParseQuery(raw)
	if err != nil {
		return TelegramUser{}, err
	}

	hash, err := hex.DecodeString(values.Get("hash"))
	if err != nil || len(hash) != sha256.Size {
		return TelegramUser{}, errors.New("invalid Telegram hash")
	}

	var keys []string
	for key := range values {
		if len(values[key]) != 1 {
			return TelegramUser{}, errors.New("duplicate Telegram parameter")
		}
		if key != "hash" {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)

	var pairs []string
	for _, key := range keys {
		pairs = append(pairs, key+"="+values.Get(key))
	}

	secret := hmac.New(sha256.New, []byte("WebAppData"))
	secret.Write([]byte(botToken))

	check := hmac.New(sha256.New, secret.Sum(nil))
	check.Write([]byte(strings.Join(pairs, "\n")))
	if !hmac.Equal(hash, check.Sum(nil)) {
		return TelegramUser{}, errors.New("invalid Telegram signature")
	}

	seconds, err := strconv.ParseInt(values.Get("auth_date"), 10, 64)
	if err != nil {
		return TelegramUser{}, errors.New("invalid auth_date")
	}
	age := time.Since(time.Unix(seconds, 0))
	if age < 0 || age > time.Hour {
		return TelegramUser{}, errors.New("expired initData")
	}

	var user TelegramUser
	if err := json.Unmarshal([]byte(values.Get("user")), &user); err != nil {
		return TelegramUser{}, err
	}
	if user.ID == 0 {
		return TelegramUser{}, errors.New("Telegram user is missing")
	}

	return user, nil
}
