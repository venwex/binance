# Binance Telegram Bot

Небольшой проект на Go для работы с Binance Spot через HTTP-сервисы и Telegram-бота. Сервис аккаунта получает профиль и балансы, сервис цен запрашивает котировки, торговый сервис отправляет рыночные ордера. Бот обращается к этим сервисам по HTTP.

## Состав проекта

| Сервис | Порт | Назначение |
| --- | --- | --- |
| `account` | 8080 | Профиль и балансы аккаунта |
| `price` | 8081 | Цены торговых пар |
| `trading` | 8082 | Рыночные заявки на покупку и продажу |
| `bot` | — | Команды Telegram |

Точки входа находятся в `cmd/`, реализация сервисов — в `internal/services/`.

## Запуск

Понадобятся Docker с Compose либо Go версии, указанной в `go.mod`. Создайте в корне проекта файл `.env`:

```dotenv
BINANCE_API_KEY=your_key
BINANCE_SECRET=your_secret
TELEGRAM_TOKEN=your_telegram_bot_token
ACCOUNT_SERVICE_URL=http://account:8080
PRICE_SERVICE_URL=http://price:8081
TRADING_SERVICE_URL=http://trading:8082
```

Для запуска всех сервисов:

```sh
docker compose up --build
```

При запуске без Docker запустите отдельно `go run ./cmd/account`, `go run ./cmd/price`, `go run ./cmd/trading` и `go run ./cmd/bot`. В этом случае задайте URL сервисов через `localhost` (`http://localhost:8080`, `http://localhost:8081`, `http://localhost:8082`). Каждый процесс читает переменные окружения и, если файл существует, `.env` из текущего каталога.

Файл `.env` содержит секреты и исключён из Git. Используйте ключ Binance с минимально необходимыми правами. Торговые запросы в текущем коде направлены на **основной Spot API Binance** и могут размещать реальные ордера.

## HTTP API

| Метод | Адрес | Параметры |
| --- | --- | --- |
| GET | `http://localhost:8080/profile` | — |
| GET | `http://localhost:8080/balances` | —; только ненулевые балансы |
| GET | `http://localhost:8080/balance?symbol=BTC` | `symbol` — название актива |
| GET | `http://localhost:8081/price?symbol=BTCUSDT` | `symbol` — торговая пара |
| GET | `http://localhost:8081/prices?symbols=BTCUSDT,ETHUSDT` | `symbols` — список пар через запятую; по умолчанию `BTCUSDT` |
| POST | `http://localhost:8082/buy` | JSON: `{"symbol":"BTCUSDT","amount":"20"}`; `amount` — сумма в котируемой валюте |
| POST | `http://localhost:8082/sell` | JSON: `{"symbol":"BTCUSDT","quantity":"0.001"}`; `quantity` — количество базового актива |

## Команды бота

- `/profile` — тип аккаунта и разрешение на торговлю.
- `/price BTCUSDT` — цена пары.
- `/buy BTCUSDT 20` — рыночная покупка на сумму 20 в котируемой валюте.
- `/sell BTCUSDT 0.001` — рыночная продажа указанного количества.

## Известные ограничения

- `price` и `trading` сейчас используют заглушку `Your API Key` в своей конфигурации. `trading` также не передаёт секретный ключ, поэтому авторизованные торговые запросы требуют доработки конфигурации.
- Telegram-клиент торговли отправляет числовые поля в JSON и ожидает HTTP 200, тогда как торговый сервис принимает строки и при успехе возвращает HTTP 201. Команды `/buy` и `/sell` через бота в текущем состоянии не работают корректно.
- В Telegram-боте нет проверки списка разрешённых пользователей. Перед использованием реальных ключей ограничьте доступ к боту и исправьте торговый сценарий.
