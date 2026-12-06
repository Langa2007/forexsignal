# Python research / PyTorch

This folder is an offline-first model research companion. Go remains the production API and signal service.

## Setup

```bash
python3 -m venv .venv
source .venv/bin/activate
pip install -r python/requirements.txt
```

Export candles for a **single pair and timeframe** to CSV with columns `time,open,high,low,close,volume`. The trained model is restricted to that pair/timeframe; train a separate model for each combination you intend to use.

```bash
python python/dataset.py --input candles.csv --output python/features.csv
python python/train.py --input python/features.csv --symbol EUR/USD --timeframe 15m \
  --epochs 30 --out python/model.pt --json-out python/model.json
```

The exported JSON model is loaded by the Go API when `MODEL_PATH` points to it (default: `python/model.json` from the repository root). Its forecast is for the next candle. The output probability is an uncalibrated research estimate, not a trading recommendation. Do chronological walk-forward validation, cost-aware labels and calibration before relying on model output. Do not randomly shuffle time-series rows.

Simple cost-assumption baseline backtest:

```bash
python python/backtest.py --input candles.csv --spread-bps 1.2 --slippage-bps 0.8
```

This is an educational baseline only. Its fill model is simplified and should not be used to estimate live returns without substantial improvements.
