package market

import (
	"errors"
	"strings"
	"testing"
)

type chainTestProvider struct {
	name    string
	err     error
	candles []Candle
}

func (p chainTestProvider) Name() string     { return p.name }
func (p chainTestProvider) Configured() bool { return true }
func (p chainTestProvider) Candles(string, string, int) ([]Candle, error) {
	return p.candles, p.err
}
func (p chainTestProvider) Quote(string) (Quote, error) {
	return Quote{}, errors.New("quote unavailable")
}

func TestChainCandlesIncludesEachProviderFailure(t *testing.T) {
	chain := NewChain(
		chainTestProvider{name: "first", err: errors.New("rate limited")},
		chainTestProvider{name: "second", err: errors.New("unsupported interval")},
	)
	_, err := chain.Candles("XAU/USD", "15m", 100)
	if err == nil {
		t.Fatal("expected provider errors")
	}
	for _, want := range []string{"first: rate limited", "second: unsupported interval"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not include %q", err, want)
		}
	}
}

func TestChainCandlesReportsEmptyProviderResponse(t *testing.T) {
	chain := NewChain(chainTestProvider{name: "empty"})
	_, err := chain.Candles("XAU/USD", "15m", 100)
	if err == nil || !strings.Contains(err.Error(), "empty: returned no candles") {
		t.Fatalf("want explicit empty candle error, got %v", err)
	}
}
