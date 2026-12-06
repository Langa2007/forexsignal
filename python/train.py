"""Train the chronological PyTorch baseline and export it for Go inference."""
import argparse
import json
from pathlib import Path

import numpy as np
import pandas as pd
import torch
from sklearn.metrics import accuracy_score, precision_score, recall_score, roc_auc_score
from sklearn.preprocessing import StandardScaler
from torch import nn

FEATURES = ['return_1', 'return_3', 'ema_9_dist', 'ema_21_dist', 'rsi_14', 'range_pct']


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--input', required=True)
    parser.add_argument('--symbol', required=True, help='Pair represented by this training data, e.g. EUR/USD')
    parser.add_argument('--timeframe', required=True, choices=['1m', '5m', '15m', '30m', '1h', '4h', '1d'],
                        help='Candle timeframe represented by this data')
    parser.add_argument('--epochs', type=int, default=30)
    parser.add_argument('--out', default='model.pt')
    parser.add_argument('--json-out', default='model.json')
    args = parser.parse_args()
    if args.epochs < 1:
        raise SystemExit('--epochs must be positive')

    df = pd.read_csv(args.input).dropna(subset=FEATURES + ['target_up'])
    x = df[FEATURES].to_numpy(dtype=np.float32)
    y = df.target_up.to_numpy(dtype=np.float32)
    n = len(df)
    train_end = int(n * .70)
    validation_end = int(n * .85)
    if train_end < 50 or validation_end - train_end < 10 or n - validation_end < 10:
        raise SystemExit('Need more chronological rows (at least ~70 recommended)')

    scaler = StandardScaler().fit(x[:train_end])
    x = scaler.transform(x).astype(np.float32)
    x_tensor = torch.tensor(x)
    y_tensor = torch.tensor(y).reshape(-1, 1)

    model = nn.Sequential(
        nn.Linear(len(FEATURES), 32),
        nn.ReLU(),
        nn.Dropout(.15),
        nn.Linear(32, 16),
        nn.ReLU(),
        nn.Linear(16, 1),
    )
    optimizer = torch.optim.AdamW(model.parameters(), lr=1e-3)
    loss_fn = nn.BCEWithLogitsLoss()
    for epoch in range(args.epochs):
        model.train()
        optimizer.zero_grad()
        loss = loss_fn(model(x_tensor[:train_end]), y_tensor[:train_end])
        loss.backward()
        optimizer.step()
        if (epoch + 1) % 5 == 0:
            print(f'epoch={epoch + 1} train_loss={loss.item():.4f}')

    model.eval()
    with torch.no_grad():
        probabilities = torch.sigmoid(model(x_tensor[validation_end:])).numpy().ravel()
    predictions = (probabilities >= .5).astype(int)
    truth = y[validation_end:].astype(int)
    metrics = {
        'accuracy': float(accuracy_score(truth, predictions)),
        'precision': float(precision_score(truth, predictions, zero_division=0)),
        'recall': float(recall_score(truth, predictions, zero_division=0)),
        'test_rows': len(truth),
    }
    try:
        metrics['roc_auc'] = float(roc_auc_score(truth, probabilities))
    except ValueError:
        metrics['roc_auc'] = None
    print(json.dumps(metrics, indent=2))

    linear_layers = [layer for layer in model if isinstance(layer, nn.Linear)]
    exported = {
        'version': 1,
        'symbol': args.symbol,
        'timeframe': args.timeframe,
        'features': FEATURES,
        'scaler_mean': scaler.mean_.tolist(),
        'scaler_scale': scaler.scale_.tolist(),
        'layers': [
            {'weights': layer.weight.detach().tolist(), 'bias': layer.bias.detach().tolist()}
            for layer in linear_layers
        ],
        'metrics': metrics,
        'note': 'Research baseline; probabilities are not calibrated and are not a trading recommendation.',
    }
    model_path = Path(args.out)
    model_path.parent.mkdir(parents=True, exist_ok=True)
    torch.save({
        'state_dict': model.state_dict(),
        'features': FEATURES,
        'scaler_mean': scaler.mean_.tolist(),
        'scaler_scale': scaler.scale_.tolist(),
        'metrics': metrics,
    }, model_path)
    json_path = Path(args.json_out)
    json_path.parent.mkdir(parents=True, exist_ok=True)
    json_path.write_text(json.dumps(exported, indent=2) + '\n', encoding='utf-8')
    print(f'Saved research model to {model_path} and Go inference model to {json_path}.')


if __name__ == '__main__':
    main()
