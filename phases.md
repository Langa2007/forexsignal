# Development phases

## Phase 1 — Data and API (included)
- Go HTTP service, health check, market list, market candles and signal endpoints.
- Twelve Data + OANDA candle adapters; synthetic demo fallback marked explicitly.
- PostgreSQL JSONB signal persistence with memory fallback.

## Phase 2 — Signal engine (included baseline)
- EMA trend, RSI momentum, ATR-based levels and multi-strategy expiry.
- BUY/SELL/NO_TRADE decisions, reason list, timestamp and mandatory DYOR.
- Heuristic confidence is not a calibrated win probability.

## Phase 3 — Vue dashboard (included)
- Market/strategy/timeframe controls, latest signal, levels, indicator values and history.
- Local Vite port 3000 with strictPort enabled.

## Phase 4 — Backtesting (foundation)
- Persist candles/signals and add historical outcome evaluator.
- Add spread/slippage, commissions, stop/target ordering, max drawdown, expectancy, profit factor, coverage and calibration.
- Avoid look-ahead; use chronological walk-forward folds.

## Phase 5 — PyTorch research (starter included)
- Feature dataset builder and chronological MLP baseline.
- Add target definitions (target-first barrier, fixed horizon), normalization fitted on train only, model registry and reproducibility metadata.

## Phase 6 — Paper trading
- Broker quote adapter, simulated fills, position sizing, max risk/day, daily loss cutoff, trade ledger and reconciliation.
- Test with unseen periods and paper account; require stable results across sessions and regimes.

## Phase 7 — Controlled live execution (not included)
- Implement provider-specific broker adapter and secret management.
- Require explicit enable flag, allowlisted pairs, risk caps, idempotent order IDs, kill switch, stale-price checks, max spread, account reconciliation and audit logs.
- Start with minimum size and manual approval; no accuracy threshold alone should enable live trading.
