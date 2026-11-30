package analysis

import (
	"github.com/Langa2007/forex-signal-platform/internal/market"
	"math"
)

func EMA(values []float64, period int) float64 {
	if len(values) == 0 || period <= 0 {
		return 0
	}
	if len(values) < period {
		period = len(values)
	}
	k := 2 / float64(period+1)
	v := values[0]
	for _, x := range values[1:] {
		v = x*k + v*(1-k)
	}
	return v
}
func RSI(values []float64, period int) float64 {
	if len(values) < period+1 {
		return 50
	}
	gain, loss := 0.0, 0.0
	start := len(values) - period
	for i := start; i < len(values); i++ {
		d := values[i] - values[i-1]
		if d > 0 {
			gain += d
		} else {
			loss -= d
		}
	}
	if loss == 0 {
		if gain == 0 {
			return 50
		}
		return 100
	}
	rs := (gain / float64(period)) / (loss / float64(period))
	return 100 - 100/(1+rs)
}
func ATR(cs []market.Candle, period int) float64 {
	if len(cs) < 2 {
		return 0
	}
	start := len(cs) - period
	if start < 1 {
		start = 1
	}
	sum := 0.0
	n := 0
	for i := start; i < len(cs); i++ {
		prev := cs[i-1].Close
		tr := math.Max(cs[i].High-cs[i].Low, math.Max(math.Abs(cs[i].High-prev), math.Abs(cs[i].Low-prev)))
		sum += tr
		n++
	}
	if n == 0 {
		return 0
	}
	return sum / float64(n)
}
func closes(cs []market.Candle) []float64 {
	v := make([]float64, len(cs))
	for i, c := range cs {
		v[i] = c.Close
	}
	return v
}
