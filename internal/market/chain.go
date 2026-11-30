package market

import "fmt"

// Chain tries each provider in order and returns the first success.
// It never falls back to synthetic/demo data — all providers must be real.
type Chain struct {
	providers []Provider
}

// NewChain creates a provider chain from a list of real data providers.
// Providers are tried left-to-right; unconfigured providers are skipped.
func NewChain(providers ...Provider) *Chain {
	return &Chain{providers: providers}
}

func (c *Chain) Name() string {
	for _, p := range c.providers {
		if p.Configured() {
			return p.Name()
		}
	}
	return "none"
}

func (c *Chain) Configured() bool {
	for _, p := range c.providers {
		if p.Configured() {
			return true
		}
	}
	return false
}

func (c *Chain) Candles(symbol, timeframe string, limit int) ([]Candle, error) {
	var last error
	for _, p := range c.providers {
		if !p.Configured() {
			continue
		}
		cs, err := p.Candles(symbol, timeframe, limit)
		if err == nil && len(cs) > 0 {
			return cs, nil
		}
		last = err
	}
	if last != nil {
		return nil, fmt.Errorf("all providers failed; last error: %w", last)
	}
	return nil, fmt.Errorf("no configured provider could return data for %s %s", symbol, timeframe)
}

func (c *Chain) Quote(symbol string) (Quote, error) {
	var last error
	for _, p := range c.providers {
		if !p.Configured() {
			continue
		}
		q, err := p.Quote(symbol)
		if err == nil {
			return q, nil
		}
		last = err
	}
	if last != nil {
		return Quote{}, fmt.Errorf("all providers failed for quote %s; last error: %w", symbol, last)
	}
	return Quote{}, fmt.Errorf("no configured provider available for quote %s", symbol)
}
