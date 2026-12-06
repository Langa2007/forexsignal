"""Download historical forex candles from Twelve Data into a local CSV."""
import argparse
import csv
import json
import os
from pathlib import Path
from urllib.error import HTTPError, URLError
from urllib.parse import urlencode
from urllib.request import urlopen


INTERVALS = {
    '1m': '1min',
    '5m': '5min',
    '15m': '15min',
    '30m': '30min',
    '1h': '1h',
    '4h': '4h',
    '1d': '1day',
}
FIELDS = ('time', 'open', 'high', 'low', 'close', 'volume')


def read_env_value(path, key):
    """Read one plain KEY=value line without sourcing or executing the file."""
    for line in Path(path).read_text(encoding='utf-8').splitlines():
        line = line.strip()
        if not line or line.startswith('#') or '=' not in line:
            continue
        name, value = line.split('=', 1)
        if name.strip() == key:
            value = value.strip()
            if len(value) >= 2 and value[0] == value[-1] and value[0] in ('"', "'"):
                value = value[1:-1]
            return value
    return ''


def fetch(symbol, timeframe, count, api_key):
    params = urlencode({
        'symbol': symbol,
        'interval': INTERVALS[timeframe],
        'outputsize': count,
        'timezone': 'UTC',
        'apikey': api_key,
    })
    try:
        with urlopen(f'https://api.twelvedata.com/time_series?{params}', timeout=30) as response:
            payload = json.load(response)
    except HTTPError as exc:
        raise SystemExit(f'Twelve Data returned HTTP {exc.code}') from None
    except URLError as exc:
        raise SystemExit(f'Could not reach Twelve Data: {exc.reason}') from None
    except (TimeoutError, json.JSONDecodeError) as exc:
        raise SystemExit(f'Could not read Twelve Data response: {exc}') from None

    if payload.get('status') == 'error':
        raise SystemExit(f"Twelve Data error: {payload.get('message', 'unknown provider error')}")
    values = payload.get('values')
    if not isinstance(values, list) or not values:
        raise SystemExit('Twelve Data returned no candle values')

    candles = []
    for value in values:
        try:
            candle = {
                'time': value['datetime'],
                'open': float(value['open']),
                'high': float(value['high']),
                'low': float(value['low']),
                'close': float(value['close']),
                'volume': float(value.get('volume') or 0),
            }
        except (KeyError, TypeError, ValueError):
            continue
        candles.append(candle)
    candles.sort(key=lambda candle: candle['time'])
    if not candles:
        raise SystemExit('Twelve Data returned no valid OHLC candles')
    return candles


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--symbol', default='EUR/USD')
    parser.add_argument('--timeframe', choices=INTERVALS, default='15m')
    parser.add_argument('--count', type=int, default=5000)
    parser.add_argument('--output', default='python/candles_EURUSD_15m.csv')
    parser.add_argument('--env-file', default='.env')
    args = parser.parse_args()
    if not 1 <= args.count <= 5000:
        parser.error('--count must be between 1 and 5000')

    api_key = os.environ.get('TWELVEDATA_API_KEY') or read_env_value(
        args.env_file, 'TWELVEDATA_API_KEY'
    )
    if not api_key:
        raise SystemExit('Set TWELVEDATA_API_KEY or add it to the selected env file')

    candles = fetch(args.symbol, args.timeframe, args.count, api_key)
    output = Path(args.output)
    output.parent.mkdir(parents=True, exist_ok=True)
    with output.open('w', newline='', encoding='utf-8') as file:
        writer = csv.DictWriter(file, fieldnames=FIELDS)
        writer.writeheader()
        writer.writerows(candles)
    print(f'Saved {len(candles)} chronological {args.symbol} {args.timeframe} candles to {output}')


if __name__ == '__main__':
    main()
