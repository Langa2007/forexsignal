package market

import (
	"fmt"
	"math"
	"time"
)

type Demo struct{}

func (Demo) Name() string     { return "demo" }
func (Demo) Configured() bool { return true }
func (Demo) Candles(symbol, tf string, limit int) ([]Candle, error) {
	if limit < 1 || limit > 500 {
		limit = 200
	}
	base := 1.08
	if symbol == "USD/JPY" {
		base = 150
	}
	step := time.Minute
	switch tf {
	case "5m":
		step = 5 * time.Minute
	case "15m":
		step = 15 * time.Minute
	case "30m":
		step = 30 * time.Minute
	case "1h":
		step = time.Hour
	case "4h":
		step = 4 * time.Hour
	case "1d":
		step = 24 * time.Hour
	}
	now := time.Now().UTC().Truncate(step)
	out := make([]Candle, 0, limit)
	for i := limit - 1; i >= 0; i-- {
		t := now.Add(-time.Duration(i) * step)
		x := float64(i)
		c := base + math.Sin(x/7)*0.002 + math.Sin(x/19)*0.001 + float64(limit-i)*0.000002
		o := c - math.Sin(x)*0.0002
		out = append(out, Candle{Symbol: symbol, Timeframe: tf, Time: t, Open: o, High: math.Max(o, c) + 0.0003, Low: math.Min(o, c) - 0.0003, Close: c, Volume: 100 + float64(i%37)})
	}
	return out, nil
}
func (Demo) Quote(symbol string) (Quote, error) {
	cs, _ := Demo{}.Candles(symbol, "1m", 2)
	c := cs[len(cs)-1].Close
	return Quote{Symbol: symbol, Bid: c - 0.00005, Ask: c + 0.00005, Time: time.Now().UTC(), Source: "demo"}, nil
}

var _ = fmt.Sprintf
