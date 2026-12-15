# Binance Trading System

A Go-based cryptocurrency trading integration that connects Telegram users to Binance Spot through independent HTTP services. The project explores service boundaries, financial API integration, credential management and authentication.

**Stack:** Go 1.26, net/http, PostgreSQL (pgx), Binance Connector SDK, Telegram Bot API, goose, Docker Compose, structured logging with slog.

> **Safety:** Trading commands use the production Binance Spot API and can submit real market orders. This is a portfolio project, not a production-ready trading platform or a paper-trading simulator. Do not use live credentials for casual demonstrations.

## Architecture

```mermaid
flowchart LR
    U["Telegram user"] --> TG["Telegram Bot API"]
    U --> MA["Telegram Mini App"]
    TG -->|Long polling| B["Bot"]
    B -->|Profile / balances| A["Account :8080"]
    B -->|Market quotes| P["Price :8081"]
    B -->|Buy / sell| T["Trading :8082"]
    MA -->|HTTPS: initData + credentials| H["HTTPS entry point"]
    H --> C["Credentials :8084"]
    A -->|Bearer token + Telegram ID| C
    T -->|Bearer token + Telegram ID| C
    C -->|Encrypted credentials| DB[("PostgreSQL")]
    M["goose migrations"] --> DB
    A -->|Private account API| X["Binance Spot API"]
    P -->|Public market API| X
    T -->|Market order API| X
    B -->|Responses| TG
```

### Service boundaries

| Component | Responsibility |
| --- | --- |
| Bot | Telegram command handling and HTTP clients for the backend services |
| Account | Account profile and asset balances |
| Price | Public market quotes for one or multiple trading pairs |
| Trading | Market buy and sell order submission |
| Credentials | Mini App onboarding, encrypted storage and authorized credential retrieval |
| PostgreSQL | User records and encrypted Binance credentials |
| Migrate | Database schema migrations using goose |

The bot extracts the Telegram user ID and calls the appropriate service with an internal Bearer token. Account and Trading retrieve user credentials from the Credentials service and construct Binance SDK clients. Price uses public endpoints and does not need user credentials.

## Security and integration design

- Telegram Mini App `initData` is validated server-side using HMAC-SHA256, constant-time signature comparison and a one-hour freshness window.
- Internal HTTP endpoints require a shared Bearer token validated against its configured hash.
- User API keys and secrets are encrypted at rest with AES-256-GCM using a 32-byte encryption key and random nonces.
- Credential onboarding and disconnection are managed through the Mini App; disconnection soft-deletes records.
- Binance errors are mapped to HTTP responses, and services use structured logging.

Implementation: [credential encryption](internal/services/binance_credentials/encryption.go), [Telegram validation](internal/services/binance_credentials/handler.go), [authentication middleware](internal/middleware/auth.go), [trading service](internal/services/trading/service.go).

The shared internal token is not equivalent to per-service identity or mutual TLS. Credentials are decrypted for authorized internal requests; the local Compose transport is HTTP. A hardened deployment would need private service networking, transport encryption, secret management and tighter authorization.

## Features

- Retrieve account profile and individual or nonzero asset balances.
- Retrieve market quotes for individual or multiple symbols.
- Submit market buys by quote-currency amount and market sells by base-asset quantity.
- Connect, disconnect and reconnect user credentials through a Telegram Mini App.

## Local setup

Prerequisites: Docker with Compose and a Telegram bot token. Create a local `.env` file (excluded from Git), using the following configuration. Placeholders are not valid credentials.

```dotenv
TELEGRAM_TOKEN=<bot-token>
SERVICE_AUTH_TOKEN=<random-internal-token>
SERVICE_AUTH_TOKEN_HASH=<hex-sha256-of-internal-token>
IDENTITY_ENCRYPTION_KEY=<base64-encoded-32-random-bytes>

POSTGRES_USER=postgres
POSTGRES_PASSWORD=<local-database-password>
POSTGRES_DB=postgres

ACCOUNT_SERVICE_URL=http://account:8080
PRICE_SERVICE_URL=http://price:8081
TRADING_SERVICE_URL=http://trading:8082
IDENTITY_SERVICE_URL=http://binance_credentials:8084
```

The token hash must match the internal token. Keep the same encryption key across restarts if existing encrypted records must remain readable. Do not commit real credentials.

```sh
docker compose up --build
```

Compose starts PostgreSQL, applies migrations and starts the Go services. The Mini App also requires a public HTTPS entry point and Telegram menu configuration. Compose alone does not provision HTTPS. Restrict any external entry point to the required public Mini App routes rather than exposing internal credential retrieval.

## Telegram commands

| Command | Purpose |
| --- | --- |
| `/profile` | Account type and trading permission |
| `/balance BTC` | Balance for an asset |
| `/balances` | Nonzero asset balances |
| `/price BTCUSDT` | Quote for one pair |
| `/prices BTCUSDT ETHUSDT` | Quotes for multiple pairs |
| `/buy BTCUSDT 20` | Market buy with 20 USDT (live order) |
| `/sell BTCUSDT 0.001` | Market sell of 0.001 BTC (live order) |

## HTTP API

| Service | Routes |
| --- | --- |
| Account | `GET /profile/{telegramID}`, `GET /balances/{telegramID}`, `GET /balance/{telegramID}?symbol=BTC` |
| Price | `GET /price?symbol=BTCUSDT`, `GET /prices?symbols=BTCUSDT,ETHUSDT` |
| Trading | `POST /buy/{telegramID}`, `POST /sell/{telegramID}` |
| Credentials | `POST /sign-up`, `POST /sign-out`, `GET /identify/{telegram_id}` |

Account, Price, Trading and the internal identify route require the internal Bearer token. Sign-up and sign-out validate Telegram initData. Buy requests use JSON fields `symbol` and `amount`; sell requests use `symbol` and `quantity`. Numeric order inputs are represented as strings.

## Repository layout

| Path | Purpose |
| --- | --- |
| `cmd/` | Five service entry points |
| `internal/services/` | HTTP handlers, business logic and Binance SDK integration |
| `internal/services/binance_credentials/mini-app/` | Mini App frontend |
| `internal/middleware/` | Internal authentication |
| `internal/migrations/` | SQL migrations |
| `docker-compose.yaml` | Local deployment |
| `k8s/` | Work-in-progress Kubernetes manifests |

## Limitations and next steps

- Docker Compose is the documented local setup. Kubernetes deployment is work in progress and has not been fully validated.
- Automated tests are not currently present in the repository. Compilation alone does not prove end-to-end integration.
- A dedicated sandbox/testnet mode, automated integration tests, order idempotency and reconciliation after ambiguous external API failures would be valuable next steps; they are not claimed as implemented.
- No production readiness, security audit or performance benchmark is claimed.
