# Forex Signal Platform

A research-first, multi-timeframe forex analysis platform built with **Go**, **Python/PyTorch**, **Vue.js (JavaScript)** and **PostgreSQL**. It collects market data, computes technical features, predicts next-candle UP/DOWN/NO-TRADE outcomes, and records predictions for future evaluation and model training.

> **Risk notice:** This is software for research and decision support, not financial advice. No accuracy or profitability is guaranteed. Historical performance can be misleading. Live trading is intentionally disabled; use paper trading and independently validate results before considering execution.

## Features

- Go HTTP API and next-candle prediction engine; modular REST provider adapters.
- Twelve Data API integration and OANDA v20 pricing/candle adapter (credentials optional).
- Next-candle forecasts for the selected pair and timeframe.
- PyTorch next-candle direction model, with RSI/EMA/ATR features and explicit model scope by pair/timeframe.
- Explicit signal expiry, source timestamp, data freshness, reasons and mandatory DYOR notice.
- PostgreSQL persistence when configured; safe in-memory operation for quick local testing.
- Vue 3 + Vite dashboard, **fixed local frontend port 3000**.
- Python dataset builder, chronological split, PyTorch baseline training/evaluation.
- Docker Compose, health endpoints, environment example, tests and documentation.

## Quick start (local)

Requirements: Go 1.23+, Node.js 20+, Python 3.11+, PostgreSQL (optional for demo mode).

```bash
cp .env.example .env
# Go API (terminal 1)
go run ./cmd/server
# Vue dashboard (terminal 2)
cd web && npm install && npm run dev
```

Open `http://localhost:3000`. Go API defaults to `http://localhost:8080`.

The prediction endpoint needs a trained model; create one as described in [Train and load a prediction model](#train-and-load-a-prediction-model) before requesting forecasts.
If no provider API key is configured, the API returns a clearly marked demo-data feed for UI and development only. Demo data must never be treated as tradable market data.

## Docker

```bash
docker compose up --build
```

Frontend: `http://localhost:3000` · API: `http://localhost:8080` · PostgreSQL: `localhost:5433` (container port 5432).
The API container mounts the `python/` directory; train `python/model.json` before requesting predictions. Without it, `/api/v1/signals` returns HTTP 503.

## Configuration

See `.env.example`. Provider keys are optional for boot; configure at least one provider for real market data. Never commit `.env` or API keys.

## API

- `GET /healthz`
- `GET /api/v1/markets`
- `GET /api/v1/market?symbol=EUR/USD&timeframe=15m&limit=200`
- `GET /api/v1/signals?symbol=EUR/USD&timeframe=15m`
- `GET /api/v1/signals/latest`
- `GET /api/v1/providers`

Every prediction includes the model's estimated probability that the next candle closes up, its source/data timestamp and a DYOR disclaimer. Probabilities are not calibrated and are not guarantees. The model outputs analysis only and does not place trades.

## Train and load a prediction model

The Go API loads model JSON files from `MODEL_PATH` (the `python/` directory by default). It loads each JSON model in that directory, or when configured to a file, also discovers sibling `model*.json` files. When the EUR/USD and XAU/USD 15m model artifacts are present, both are loaded; each model only predicts its own pair/timeframe. Selecting a pair/timeframe with no model returns a clear API error and writes a server log entry instead of silently reverting to indicator rules.

```bash
python python/fetch_dataset.py --symbol EUR/USD --timeframe 15m --count 5000 \
  --output python/candles_EURUSD_15m.csv
python python/dataset.py --input python/candles_EURUSD_15m.csv --output python/features.csv
python python/train.py --input python/features.csv --symbol EUR/USD --timeframe 15m \
  --out python/model.pt --json-out python/model.json
# Set MODEL_PATH=python, then start/restart the API.
```

Train separate models for each pair/timeframe you need; save them as JSON files in `python/` (or the configured `MODEL_PATH` directory), then restart the API. Use walk-forward, out-of-sample evaluation and probability calibration before relying on forecasts. The displayed probability is a raw model estimate, not a calibrated chance of success.

## Signal accuracy and future execution

An 88% win rate is an experimental target, not a promise. Evaluate forecasts using chronological walk-forward testing, realistic spread/slippage, out-of-sample periods and paper trading. Report coverage, expectancy, profit factor, max drawdown and calibration alongside accuracy. Avoid leakage and repeated tuning against the test set.

Live execution is not implemented/enabled in this release. `internal/execution` contains a guarded interface and paper implementation. A future live adapter must require explicit configuration, risk limits, broker reconciliation, idempotency, kill switch and user approval.

## License

MIT (see `LICENSE`). Provider data remains subject to each provider's terms and licensing; check redistribution/commercial-use rights before serving data to third parties.
