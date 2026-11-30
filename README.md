# Forex Signal Platform

A research-first, multi-timeframe forex analysis platform built with **Go**, **Python/PyTorch**, **Vue.js (JavaScript)** and **PostgreSQL**. It collects market data, computes transparent technical features, creates explainable BUY/SELL/NO-TRADE signals, and records outcomes for future evaluation and model training.

> **Risk notice:** This is software for research and decision support, not financial advice. No accuracy or profitability is guaranteed. Historical performance can be misleading. Live trading is intentionally disabled; use paper trading and independently validate results before considering execution.

## Features

- Go HTTP API and signal engine; modular REST provider adapters.
- Twelve Data API integration and OANDA v20 pricing/candle adapter (credentials optional).
- Multi-timeframe strategy profiles: scalping, day trading and swing trading.
- RSI, EMA trend, ATR volatility, momentum and basic regime filters.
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

If no provider API key is configured, the API returns a clearly marked demo-data feed for UI and development only. Demo data must never be treated as tradable market data.

## Docker

```bash
docker compose up --build
```

Frontend: `http://localhost:3000` · API: `http://localhost:8080` · PostgreSQL: `localhost:5433` (container port 5432).

## Configuration

See `.env.example`. Provider keys are optional for boot; configure at least one provider for real market data. Never commit `.env` or API keys.

## API

- `GET /healthz`
- `GET /api/v1/markets`
- `GET /api/v1/market?symbol=EUR/USD&timeframe=15m&limit=200`
- `GET /api/v1/signals?symbol=EUR/USD&strategy=day&timeframe=15m`
- `GET /api/v1/signals/latest`
- `GET /api/v1/providers`

Every signal includes a DYOR disclaimer, source/data timestamp, expiry and an explanation. A signal is an analytical output, not an instruction to trade.

## Signal accuracy and future execution

An 88% win rate is an experimental target, not a promise. Evaluate signals using chronological walk-forward testing, realistic spread/slippage, out-of-sample periods and paper trading. Report coverage, expectancy, profit factor, max drawdown and calibration alongside accuracy. Avoid leakage and repeated tuning against the test set.

Live execution is not implemented/enabled in this release. `internal/execution` contains a guarded interface and paper implementation. A future live adapter must require explicit configuration, risk limits, broker reconciliation, idempotency, kill switch and user approval.

## License

MIT (see `LICENSE`). Provider data remains subject to each provider's terms and licensing; check redistribution/commercial-use rights before serving data to third parties.
