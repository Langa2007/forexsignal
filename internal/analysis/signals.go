package analysis

import (
	"fmt"
	"github.com/Langa2007/forex-signal-platform/internal/market"
	"math"
	"time"
)

const Disclaimer = "DYOR — Do Your Own Research. This automated analysis is not financial advice. Predictions can be wrong; verify current prices, spreads, market conditions and your risk exposure before trading."

type Signal struct {
	ID            string    `json:"id"`
	Symbol        string    `json:"symbol"`
	Strategy      string    `json:"strategy"`
	Timeframe     string    `json:"timeframe"`
	Direction     string    `json:"direction"`
	GeneratedAt   time.Time `json:"generated_at"`
	ExpiresAt     time.Time `json:"expires_at"`
	DataTimestamp time.Time `json:"data_timestamp"`
	DataSource    string    `json:"data_source"`
	Confidence    float64   `json:"confidence_score"`
	Entry         float64   `json:"entry"`
	StopLoss      float64   `json:"stop_loss"`
	TakeProfit    float64   `json:"take_profit"`
	RiskReward    float64   `json:"risk_reward_ratio"`
	RSI           float64   `json:"rsi"`
	EMAfast       float64   `json:"ema_fast"`
	EMAslow       float64   `json:"ema_slow"`
	ATR           float64   `json:"atr"`
	Reasons       []string  `json:"analysis"`
	Disclaimer    string    `json:"dyor_disclaimer"`
	Status        string    `json:"status"`
}

func Generate(symbol, strategy, tf, source string, cs []market.Candle, quote market.Quote) (Signal, error) {
	if len(cs) < 30 {
		return Signal{}, fmt.Errorf("need at least 30 candles; received %d", len(cs))
	}
	cl := closes(cs)
	fast := EMA(cl, 9)
	slow := EMA(cl, 21)
	rsi := RSI(cl, 14)
	atr := ATR(cs, 14)
	last := cs[len(cs)-1]
	now := time.Now().UTC()
	expiry := time.Minute * 15
	switch strategy {
	case "scalp":
		expiry = 3 * time.Minute
	case "swing":
		expiry = 24 * time.Hour
	case "day":
		expiry = 45 * time.Minute
	default:
		return Signal{}, fmt.Errorf("unknown strategy %q", strategy)
	}
	direction := "NO_TRADE"
	score := 0.0
	reasons := []string{}
	if fast > slow {
		score += 1
		reasons = append(reasons, "EMA 9 is above EMA 21 (short-term bullish trend)")
	} else if fast < slow {
		score -= 1
		reasons = append(reasons, "EMA 9 is below EMA 21 (short-term bearish trend)")
	}
	if rsi >= 52 && rsi <= 70 {
		score += 1
		reasons = append(reasons, "RSI supports bullish momentum without an extreme reading")
	} else if rsi <= 48 && rsi >= 30 {
		score -= 1
		reasons = append(reasons, "RSI supports bearish momentum without an extreme reading")
	} else if rsi > 70 || rsi < 30 {
		reasons = append(reasons, "RSI is extended; filtered to avoid chasing")
	}
	if len(cs) >= 4 {
		change := last.Close - cs[len(cs)-4].Close
		if change > 0 {
			score += 0.5
			reasons = append(reasons, "recent close-to-close momentum is positive")
		} else if change < 0 {
			score -= 0.5
			reasons = append(reasons, "recent close-to-close momentum is negative")
		}
	}
	if score >= 1.5 {
		direction = "BUY"
	} else if score <= -1.5 {
		direction = "SELL"
	} else {
		reasons = append(reasons, "indicators are not sufficiently aligned; no trade")
	}
	entry := last.Close
	if quote.Ask > 0 && quote.Bid > 0 {
		if direction == "BUY" {
			entry = quote.Ask
		} else if direction == "SELL" {
			entry = quote.Bid
		}
	}
	risk := math.Max(atr*1.5, math.Abs(entry)*0.0002)
	sl, tp := entry, entry
	if direction == "BUY" {
		sl = entry - risk
		tp = entry + risk*2
	} else if direction == "SELL" {
		sl = entry + risk
		tp = entry - risk*2
	}
	confidence := math.Min(0.88, 0.50+math.Abs(score)*0.08)
	if direction == "NO_TRADE" {
		confidence = 0.5
	}
	if atr <= 0 {
		confidence = 0.5
		direction = "NO_TRADE"
		reasons = append(reasons, "volatility estimate unavailable")
	}
	return Signal{ID: fmt.Sprintf("%s-%d", symbol, now.UnixNano()), Symbol: symbol, Strategy: strategy, Timeframe: tf, Direction: direction, GeneratedAt: now, ExpiresAt: now.Add(expiry), DataTimestamp: last.Time, DataSource: source, Confidence: confidence, Entry: entry, StopLoss: sl, TakeProfit: tp, RiskReward: 2, RSI: rsi, EMAfast: fast, EMAslow: slow, ATR: atr, Reasons: reasons, Disclaimer: Disclaimer, Status: "analysis_only"}, nil
}
