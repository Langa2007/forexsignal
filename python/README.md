# Python research / PyTorch

This folder is an offline-first model research companion. Go remains the production API and signal service.

## Setup

```bash
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
```

Export candles from the API or provider to CSV with columns `time,open,high,low,close,volume`. Example:

```bash
python dataset.py --input candles.csv --output data/features.csv
python train.py --input data/features.csv --epochs 30
```

The baseline predicts next-period direction as a research exercise. It is not a trading recommendation. Do chronological splits, walk-forward validation, cost-aware labels and calibration before deployment. Do not randomly shuffle time-series rows.

Simple cost-assumption baseline backtest:

```bash
python backtest.py --input candles.csv --spread-bps 1.2 --slippage-bps 0.8
```

This is an educational baseline only. Its fill model is simplified and should not be used to estimate live returns without substantial improvements.
