package market

import "time"

type Candle struct {
	Symbol    string    `json:"symbol"`
	Timeframe string    `json:"timeframe"`
	Time      time.Time `json:"time"`
	Open      float64   `json:"open"`
	High      float64   `json:"high"`
	Low       float64   `json:"low"`
	Close     float64   `json:"close"`
	Volume    float64   `json:"volume,omitempty"`
}
type Quote struct {
	Symbol string    `json:"symbol"`
	Bid    float64   `json:"bid"`
	Ask    float64   `json:"ask"`
	Time   time.Time `json:"time"`
	Source string    `json:"source"`
	IsLive bool      `json:"-"`
}
type Provider interface {
	Name() string
	Candles(symbol, timeframe string, limit int) ([]Candle, error)
	Quote(symbol string) (Quote, error)
	Configured() bool
}
