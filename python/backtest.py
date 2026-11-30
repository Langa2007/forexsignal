"""Simple candle-only baseline backtest; intentionally excludes live execution.
CSV input must be chronological OHLCV. Results are illustrative and should be
extended with spread, slippage, commission, financing and realistic fill rules.
"""
import argparse, json
import pandas as pd

def run(df, spread_bps=1.0, slippage_bps=1.0):
    df=df.sort_values('time').copy()
    df['ema9']=df.close.ewm(span=9,adjust=False).mean()
    df['ema21']=df.close.ewm(span=21,adjust=False).mean()
    df['ret']=df.close.pct_change().shift(-1)
    df['position']=(df.ema9>df.ema21).astype(int)*2-1
    costs=(spread_bps+slippage_bps)/10000
    df['strategy_ret']=df.position*df.ret-costs
    df=df.dropna()
    if not len(df): return {'trades':0,'net_return':0.0,'win_rate':0.0}
    active=df[df.position!=0]
    wins=int((active.strategy_ret>0).sum())
    equity=(1+df.strategy_ret).cumprod()
    peak=equity.cummax();dd=(equity/peak-1).min()
    return {'observations':int(len(df)),'trades':int(len(active)),'win_rate':float(wins/max(len(active),1)), 'net_return':float(equity.iloc[-1]-1),'max_drawdown':float(dd),'assumed_cost_bps_per_trade':spread_bps+slippage_bps}
if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('--input',required=True);p.add_argument('--spread-bps',type=float,default=1.0);p.add_argument('--slippage-bps',type=float,default=1.0);a=p.parse_args();df=pd.read_csv(a.input);print(json.dumps(run(df,a.spread_bps,a.slippage_bps),indent=2))
