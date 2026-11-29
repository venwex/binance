package main

import (
	"binance/internal/logger"
	"binance/internal/middleware"
	"binance/internal/services/binance_credentials"
	"context"
	"encoding/base64"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Print("No .env file found")
	}
	l := logger.New()

	ctx := context.Background()

	storedHash := os.Getenv("SERVICE_AUTH_TOKEN_HASH")
	if storedHash == "" {
		log.Fatal("SERVICE_AUTH_TOKEN_HASH environment variable not set")
	}

	auth := middleware.AuthMiddleware(storedHash)

	key, err := base64.StdEncoding.DecodeString(os.Getenv("IDENTITY_ENCRYPTION_KEY"))
	if err != nil {
		log.Fatal(ctx, "failed to decode stored token hash")
	}

	cryptor, err := binance_credentials.NewCryptor(key)
	if err != nil {
		log.Fatalf("failed to create cryptor: %v", err)
	}

	//connStr := "postgres://postgres:postgres@127.0.0.1:5432/postgres?sslmode=disable"
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		log.Fatal("DB_CONNECTION_STRING environment variable not set")
	}

	tgToken := os.Getenv("TELEGRAM_TOKEN")
	if tgToken == "" {
		log.Fatal("BOT_TOKEN environment variable not set")
	}

	// нужно доработать подключение к бд
	db, err := pgxpool.New(ctx, connStr)
	if err != nil {
		log.Fatal(ctx, "failed to connect to database")
	}
	defer db.Close()

	if err := db.Ping(ctx); err != nil {
		log.Fatal(ctx, "failed to ping database")
	}

	repo := binance_credentials.NewRepository(db)
	svc := binance_credentials.NewService(repo, cryptor)
	h := binance_credentials.NewHandler(svc, l, tgToken)

	fs := http.FileServer(http.Dir("/app/mini-app"))

	mux := http.NewServeMux()
	mux.Handle("GET /", fs)
	mux.HandleFunc("POST /sign-up", h.SignUp)
	mux.HandleFunc("POST /sign-out", h.SignOut)
	mux.Handle("GET /identify/{telegram_id}", auth(http.HandlerFunc(h.GetBinanceCredentials)))

	log.Fatal(http.ListenAndServe(":8084", mux))
}
