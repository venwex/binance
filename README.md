# Binance Telegram Bot

Telegram-бот для работы с Binance Spot через HTTP-сервисы на Go. Пользователь подключает собственные Binance API credentials в Telegram Mini App, после чего может смотреть цены и балансы и отправлять рыночные ордера через бота.

Проект демонстрирует взаимодействие сервисов по HTTP, хранение пользовательских credentials в PostgreSQL, проверку данных Telegram Mini App и интеграцию с Binance Spot API. Торговые команды обращаются к **основному API Binance** и могут создавать реальные ордера.

## Архитектура

```mermaid
flowchart LR
    User["Пользователь Telegram"] --> Telegram["Telegram Bot API"]
    User --> MiniApp["Telegram Mini App"]

    subgraph Application["Go-приложение"]
        Bot["bot"]
        Account["account"]
        Price["price"]
        Trading["trading"]
        Credentials["binance_credentials"]
        Migrate["goose migrations"]
    end

    Telegram -->|"updates: long polling"| Bot
    Bot -->|"ответы"| Telegram
    Bot -->|"профиль и балансы"| Account
    Bot -->|"котировки"| Price
    Bot -->|"покупка и продажа"| Trading

    MiniApp -->|"HTTPS: initData + credentials"| HTTPS["HTTPS-вход / tunnel"]
    HTTPS -->|"HTTP: sign-up, sign-out"| Credentials
    Account -->|"Bearer token + Telegram ID"| Credentials
    Trading -->|"Bearer token + Telegram ID"| Credentials

    Credentials -->|"зашифрованные ключи"| Postgres[(PostgreSQL)]
    Migrate -->|"SQL-миграции"| Postgres
    Account -->|"приватные запросы"| Binance["Binance Spot API"]
    Trading -->|"рыночные ордера"| Binance
    Price -->|"публичные котировки"| Binance
```

**Запрос из бота.** Бот получает Telegram ID из сообщения и обращается к нужному сервису с межсервисным Bearer-токеном. Для операций с аккаунтом и торговли `account` и `trading` запрашивают credentials пользователя у `binance_credentials`, создают Binance SDK-клиент и выполняют операцию. `price` использует публичные рыночные методы и не запрашивает пользовательские ключи.

**Подключение пользователя.** Mini App отправляет Binance API key и secret вместе с Telegram `initData` в `binance_credentials`. Сервер проверяет подпись и срок действия `initData`, затем шифрует credentials с помощью AES-256-GCM и сохраняет их в PostgreSQL. При отключении записи помечаются как удалённые; повторное подключение доступно через Mini App.

| Компонент | Порт | Роль |
| --- | ---: | --- |
| `bot` | — | Команды Telegram и запросы к сервисам |
| `account` | 8080 | Профиль и балансы пользователя |
| `price` | 8081 | Котировки торговых пар |
| `trading` | 8082 | Рыночные заявки на покупку и продажу |
| `binance_credentials` | 8084 | Mini App, подключение и выдача credentials внутренним сервисам |
| PostgreSQL | 5432 внутри сети Compose | Пользователи и зашифрованные credentials |
| `migrate` | — | SQL-миграции через goose |

## Стек

Go 1.26, `net/http`, Binance Connector SDK, Telegram Bot API, PostgreSQL (`pgx`), `goose`, `log/slog`, Docker Compose. В каталоге `k8s/` находятся манифесты для локального Kubernetes-развёртывания; эта часть проекта ещё дорабатывается.

## Возможности

- Просмотр профиля, баланса отдельного актива или всех ненулевых балансов.
- Получение цены одной или нескольких торговых пар.
- Рыночная покупка на сумму в котируемой валюте и продажа заданного количества базового актива.
- Подключение, отключение и повторное подключение Binance credentials через Mini App.
- Проверка подписи Telegram `initData`, межсервисный Bearer-токен и шифрование credentials в БД.
- Преобразование ошибок Binance в HTTP-ответы и структурированные логи сервисов.

## Запуск через Docker Compose

Нужны Docker с Compose и токен Telegram-бота. Создайте `.env` в корне проекта:

```dotenv
TELEGRAM_TOKEN=<токен_бота>
SERVICE_AUTH_TOKEN=<случайный_межсервисный_токен>
SERVICE_AUTH_TOKEN_HASH=<sha256_хеш_SERVICE_AUTH_TOKEN_в_hex>
IDENTITY_ENCRYPTION_KEY=<base64_от_32_случайных_байт>

POSTGRES_USER=postgres
POSTGRES_PASSWORD=<пароль_базы>
POSTGRES_DB=postgres

ACCOUNT_SERVICE_URL=http://account:8080
PRICE_SERVICE_URL=http://price:8081
TRADING_SERVICE_URL=http://trading:8082
IDENTITY_SERVICE_URL=http://binance_credentials:8084
```

`SERVICE_AUTH_TOKEN_HASH` должен соответствовать `SERVICE_AUTH_TOKEN`. `IDENTITY_ENCRYPTION_KEY` нужен для расшифровки сохранённых credentials, поэтому при перезапуске используйте тот же ключ. `.env` исключён из Git.

```sh
docker compose up --build
```

Compose запускает PostgreSQL, применяет миграции и поднимает сервисы. Для открытия Mini App в Telegram потребуется публичный HTTPS-адрес, ведущий к `binance_credentials` на порту 8084, и настройка этого адреса в меню бота. Сам Compose публикует локальный HTTP-порт и не создаёт публичный HTTPS-адрес.

## Команды бота

| Команда | Действие |
| --- | --- |
| `/profile` | Тип аккаунта и разрешение на торговлю |
| `/balance BTC` | Баланс актива BTC |
| `/balances` | Все ненулевые балансы |
| `/price BTCUSDT` | Цена одной пары |
| `/prices BTCUSDT ETHUSDT` | Цены нескольких пар |
| `/buy BTCUSDT 20` | Рыночная покупка на 20 USDT |
| `/sell BTCUSDT 0.001` | Рыночная продажа 0.001 BTC |

## HTTP-маршруты

| Сервис | Маршруты |
| --- | --- |
| `account` | `GET /profile/{telegramID}`, `GET /balances/{telegramID}`, `GET /balance/{telegramID}?symbol=BTC` |
| `price` | `GET /price?symbol=BTCUSDT`, `GET /prices?symbols=BTCUSDT,ETHUSDT` |
| `trading` | `POST /buy/{telegramID}`, `POST /sell/{telegramID}` |
| `binance_credentials` | `POST /sign-up`, `POST /sign-out`, `GET /identify/{telegram_id}` |

`account`, `price`, `trading` и внутренний `/identify/{telegram_id}` требуют межсервисный Bearer-токен. `/sign-up` и `/sign-out` проверяют Telegram `initData` на сервере. Для `buy` передаются JSON-поля `symbol` и `amount`, для `sell` — `symbol` и `quantity`; числовые значения передаются строками.

## Структура проекта и статус

```text
cmd/                                точки входа сервисов
internal/services/                  HTTP-обработчики, бизнес-логика и Binance SDK
internal/services/binance_credentials/mini-app/
                                    интерфейс Telegram Mini App
internal/migrations/                SQL-миграции goose
k8s/                                манифесты Kubernetes
docker-compose.yaml                 локальный запуск сервисов и БД
```

Docker Compose описывает локальный запуск. Kubernetes-манифесты в `k8s/` находятся в работе: Job миграций, образы приложений и публичный HTTPS для Mini App ещё требуют проверки в кластере. Автоматических тестов в репозитории пока нет; успешная компиляция не подтверждает полный сценарий с Telegram и Binance.
