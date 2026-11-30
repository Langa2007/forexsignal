"""Small PyTorch MLP baseline with chronological train/validation/test split."""
import argparse, json
import numpy as np
import pandas as pd
import torch
from torch import nn
from sklearn.preprocessing import StandardScaler
from sklearn.metrics import accuracy_score, precision_score, recall_score, roc_auc_score
FEATURES=['return_1','return_3','ema_9','ema_21','rsi_14','range_pct']
def main():
 p=argparse.ArgumentParser();p.add_argument('--input',required=True);p.add_argument('--epochs',type=int,default=30);p.add_argument('--out',default='model.pt');a=p.parse_args()
 df=pd.read_csv(a.input).dropna(subset=FEATURES+['target_up']);x=df[FEATURES].to_numpy(dtype=np.float32);y=df.target_up.to_numpy(dtype=np.float32)
 n=len(df);tr=int(n*.70);va=int(n*.85)
 if tr<50 or va-tr<10 or n-va<10:raise SystemExit('Need more chronological rows (at least ~70 recommended)')
 scaler=StandardScaler().fit(x[:tr]);x=scaler.transform(x).astype(np.float32)
 xt=torch.tensor(x);yt=torch.tensor(y).reshape(-1,1)
 model=nn.Sequential(nn.Linear(len(FEATURES),32),nn.ReLU(),nn.Dropout(.15),nn.Linear(32,16),nn.ReLU(),nn.Linear(16,1))
 opt=torch.optim.AdamW(model.parameters(),lr=1e-3);loss_fn=nn.BCEWithLogitsLoss()
 for epoch in range(a.epochs):
  model.train();opt.zero_grad();loss=loss_fn(model(xt[:tr]),yt[:tr]);loss.backward();opt.step()
  if (epoch+1)%5==0:print(f'epoch={epoch+1} train_loss={loss.item():.4f}')
 model.eval()
 with torch.no_grad():prob=torch.sigmoid(model(xt[va:])).numpy().ravel()
 pred=(prob>=.5).astype(int);truth=y[va:].astype(int)
 metrics={'accuracy':float(accuracy_score(truth,pred)),'precision':float(precision_score(truth,pred,zero_division=0)),'recall':float(recall_score(truth,pred,zero_division=0)),'test_rows':len(truth)}
 try:metrics['roc_auc']=float(roc_auc_score(truth,prob))
 except ValueError:metrics['roc_auc']=None
 print(json.dumps(metrics,indent=2))
 torch.save({'state_dict':model.state_dict(),'features':FEATURES,'scaler_mean':scaler.mean_.tolist(),'scaler_scale':scaler.scale_.tolist(),'metrics':metrics},a.out)
 print(f'Saved research model to {a.out}; not approved for live trading.')
if __name__=='__main__':main()
