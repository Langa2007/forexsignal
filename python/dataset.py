"""Build leakage-aware baseline features from OHLCV CSV."""
import argparse
import pandas as pd
import numpy as np

def build(path):
    df=pd.read_csv(path).sort_values('time').drop_duplicates('time').reset_index(drop=True)
    for col in ['open','high','low','close']:
        df[col]=pd.to_numeric(df[col],errors='coerce')
    df['return_1']=df.close.pct_change()
    df['return_3']=df.close.pct_change(3)
    ema_9=df.close.ewm(span=9,adjust=False).mean()
    ema_21=df.close.ewm(span=21,adjust=False).mean()
    df['ema_9_dist']=(df.close-ema_9)/ema_9
    df['ema_21_dist']=(df.close-ema_21)/ema_21
    delta=df.close.diff();gain=delta.clip(lower=0).rolling(14).mean();loss=(-delta.clip(upper=0)).rolling(14).mean()
    rs=gain/loss.replace(0,np.nan);df['rsi_14']=100-(100/(1+rs))
    df.loc[(loss == 0) & (gain > 0),'rsi_14']=100
    df.loc[(loss == 0) & (gain == 0),'rsi_14']=50
    df['range_pct']=(df.high-df.low)/df.close
    df['target_up']=(df.close.shift(-1)>df.close).astype(int)
    features=['return_1','return_3','ema_9_dist','ema_21_dist','rsi_14','range_pct']
    df[features]=df[features].replace([np.inf,-np.inf],np.nan)
    return df.dropna(subset=features).iloc[:-1].reset_index(drop=True)
if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('--input',required=True);p.add_argument('--output',required=True);a=p.parse_args();out=build(a.input);out.to_csv(a.output,index=False);print(f'Wrote {len(out)} rows to {a.output}')
