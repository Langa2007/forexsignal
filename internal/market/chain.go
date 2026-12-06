package market

import (
	"errors"
	"fmt"
)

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
	var failures []error
	for _, p := range c.providers {
		if !p.Configured() {
			continue
		}
		cs, err := p.Candles(symbol, timeframe, limit)
		if err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", p.Name(), err))
			continue
		}
		if len(cs) > 0 {
			return cs, nil
		}
		failures = append(failures, fmt.Errorf("%s: returned no candles", p.Name()))
	}
	if len(failures) > 0 {
		return nil, fmt.Errorf("all providers failed: %w", errors.Join(failures...))
	}
	return nil, fmt.Errorf("no configured provider could return data for %s %s", symbol, timeframe)
}

func (c *Chain) Quote(symbol string) (Quote, error) {
	var failures []error
	for _, p := range c.providers {
		if !p.Configured() {
			continue
		}
		q, err := p.Quote(symbol)
		if err == nil {
			return q, nil
		}
		failures = append(failures, fmt.Errorf("%s: %w", p.Name(), err))
	}
	if len(failures) > 0 {
		return Quote{}, fmt.Errorf("all providers failed for quote %s: %w", symbol, errors.Join(failures...))
	}
	return Quote{}, fmt.Errorf("no configured provider available for quote %s", symbol)
}
