package analysis

import (
	"fmt"
	"github.com/Langa2007/forex-signal-platform/internal/market"
	"math"
	"time"
)

const Disclaimer = "DYOR — Do Your Own Research. This automated analysis is not financial advice. Predictions can be wrong; verify current prices, spreads, market conditions and your risk exposure before trading."

type Signal struct {
	ID                     string    `json:"id"`
	Symbol                 string    `json:"symbol"`
	Strategy               string    `json:"strategy"`
	Timeframe              string    `json:"timeframe"`
	Direction              string    `json:"direction"`
	ForecastHorizon        string    `json:"forecast_horizon"`
	PredictedUpProbability float64   `json:"predicted_up_probability"`
	CurrentPrice           float64   `json:"current_price"`
	CurrentPriceTimestamp  time.Time `json:"current_price_timestamp"`
	CurrentPriceSource     string    `json:"current_price_source"`
	CurrentPriceIsQuote    bool      `json:"current_price_is_quote"`
	GeneratedAt            time.Time `json:"generated_at"`
	ExpiresAt              time.Time `json:"expires_at"`
	DataTimestamp          time.Time `json:"data_timestamp"`
	DataSource             string    `json:"data_source"`
	Confidence             float64   `json:"confidence_score"`
	Entry                  float64   `json:"entry"`
	StopLoss               float64   `json:"stop_loss"`
	TakeProfit             float64   `json:"take_profit"`
	RiskReward             float64   `json:"risk_reward_ratio"`
	RSI                    float64   `json:"rsi"`
	EMAfast                float64   `json:"ema_fast"`
	EMAslow                float64   `json:"ema_slow"`
	ATR                    float64   `json:"atr"`
	Reasons                []string  `json:"analysis"`
	Disclaimer             string    `json:"dyor_disclaimer"`
	Status                 string    `json:"status"`
}

func Generate(symbol, tf, source string, cs []market.Candle, quote market.Quote, probabilityUp float64) (Signal, error) {
	if len(cs) < 30 {
		return Signal{}, fmt.Errorf("need at least 30 candles; received %d", len(cs))
	}
	if probabilityUp < 0 || probabilityUp > 1 || math.IsNaN(probabilityUp) || math.IsInf(probabilityUp, 0) {
		return Signal{}, fmt.Errorf("invalid up probability %v", probabilityUp)
	}
	cl := closes(cs)
	fast := EMA(cl, 9)
	slow := EMA(cl, 21)
	rsi := RSI(cl, 14)
	atr := ATR(cs, 14)
	last := cs[len(cs)-1]
	now := time.Now().UTC()
	expiry, ok := timeframeDuration(tf)
	if !ok {
		return Signal{}, fmt.Errorf("unsupported prediction timeframe %q", tf)
	}
	direction := "NO_TRADE"
	reasons := []string{fmt.Sprintf("model estimates %.1f%% probability that the next %s candle closes up", probabilityUp*100, tf)}
	if probabilityUp >= 0.55 {
		direction = "UP"
	} else if probabilityUp <= 0.45 {
		direction = "DOWN"
	} else {
		reasons = append(reasons, "forecast is too close to even odds; no directional call")
	}
	entry := last.Close
	if quote.Ask > 0 && quote.Bid > 0 {
		if direction == "UP" {
			entry = quote.Ask
		} else if direction == "DOWN" {
			entry = quote.Bid
		}
	}
	risk := math.Max(atr*1.5, math.Abs(entry)*0.0002)
	sl, tp := entry, entry
	if direction == "UP" {
		sl = entry - risk
		tp = entry + risk*2
	} else if direction == "DOWN" {
		sl = entry + risk
		tp = entry - risk*2
	}
	confidence := math.Max(probabilityUp, 1-probabilityUp)
	if direction == "NO_TRADE" {
		sl, tp = entry, entry
	}
	riskReward := 2.0
	if direction == "NO_TRADE" {
		riskReward = 0
	}
	currentPrice := last.Close
	currentPriceTimestamp := last.Time
	currentPriceSource := source
	currentPriceIsQuote := false
	quoteTimestampValid := quote.IsLive && !quote.Time.IsZero() && !quote.Time.After(now.Add(time.Minute)) && now.Sub(quote.Time) <= expiry*3
	if quoteTimestampValid && finite(quote.Bid) && finite(quote.Ask) && quote.Bid > 0 && quote.Ask >= quote.Bid {
		currentPrice = (quote.Bid + quote.Ask) / 2
		currentPriceTimestamp = quote.Time
		if quote.Source != "" {
			currentPriceSource = quote.Source
		}
		currentPriceIsQuote = true
	}
	return Signal{ID: fmt.Sprintf("%s-%d", symbol, now.UnixNano()), Symbol: symbol, Strategy: "next_candle", Timeframe: tf, ForecastHorizon: "next_candle", PredictedUpProbability: probabilityUp, CurrentPrice: currentPrice, CurrentPriceTimestamp: currentPriceTimestamp, CurrentPriceSource: currentPriceSource, CurrentPriceIsQuote: currentPriceIsQuote, Direction: direction, GeneratedAt: now, ExpiresAt: now.Add(expiry), DataTimestamp: last.Time, DataSource: source, Confidence: confidence, Entry: entry, StopLoss: sl, TakeProfit: tp, RiskReward: riskReward, RSI: rsi, EMAfast: fast, EMAslow: slow, ATR: atr, Reasons: reasons, Disclaimer: Disclaimer, Status: "prediction_only"}, nil
}

func timeframeDuration(tf string) (time.Duration, bool) {
	switch tf {
	case "1m":
		return time.Minute, true
	case "5m":
		return 5 * time.Minute, true
	case "15m":
		return 15 * time.Minute, true
	case "30m":
		return 30 * time.Minute, true
	case "1h":
		return time.Hour, true
	case "4h":
		return 4 * time.Hour, true
	case "1d":
		return 24 * time.Hour, true
	default:
		return 0, false
	}
}
