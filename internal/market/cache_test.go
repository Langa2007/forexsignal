package market

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type stubCacheProvider struct {
	candleCalls atomic.Int32
	quoteCalls  atomic.Int32
	err         error
	gate        chan struct{}
}

func (p *stubCacheProvider) Name() string     { return "stub" }
func (p *stubCacheProvider) Configured() bool { return true }

func (p *stubCacheProvider) Candles(symbol, timeframe string, limit int) ([]Candle, error) {
	p.candleCalls.Add(1)
	if p.gate != nil {
		<-p.gate
	}
	if p.err != nil {
		return nil, p.err
	}
	out := make([]Candle, limit)
	base := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	for i := range out {
		out[i] = Candle{
			Symbol:    symbol,
			Timeframe: timeframe,
			Time:      base.Add(time.Duration(i) * 15 * time.Minute),
			Open:      100 + float64(i),
			High:      101 + float64(i),
			Low:       99 + float64(i),
			Close:     100.5 + float64(i),
		}
	}
	return out, nil
}

func (p *stubCacheProvider) Quote(symbol string) (Quote, error) {
	p.quoteCalls.Add(1)
	if p.err != nil {
		return Quote{}, p.err
	}
	return Quote{Symbol: symbol, Bid: 3790.4, Ask: 3790.6, Time: time.Now().UTC(), Source: "stub", IsLive: true}, nil
}

func TestCachedProviderDeduplicatesAndHonorsTTL(t *testing.T) {
	stub := &stubCacheProvider{gate: make(chan struct{})}
	now := time.Date(2026, 12, 6, 9, 0, 0, 0, time.UTC)
	cached := NewCachedProvider(stub, 30*time.Second).(*CachedProvider)
	cached.now = func() time.Time { return now }

	var wg sync.WaitGroup
	var cs120, cs200 []Candle
	var err120, err200 error
	wg.Add(2)
	go func() {
		defer wg.Done()
		cs120, err120 = cached.Candles("XAU/USD", "15m", 120)
	}()
	go func() {
		defer wg.Done()
		cs200, err200 = cached.Candles("XAU/USD", "15m", 200)
	}()
	// Let both goroutines enter or queue on singleflight before releasing upstream.
	time.Sleep(20 * time.Millisecond)
	close(stub.gate)
	wg.Wait()

	if err120 != nil || err200 != nil {
		t.Fatalf("unexpected candle errors: %v / %v", err120, err200)
	}
	if len(cs120) != 120 || len(cs200) != 200 {
		t.Fatalf("unexpected candle counts: got %d and %d", len(cs120), len(cs200))
	}
	if stub.candleCalls.Load() != 1 {
		t.Fatalf("expected concurrent 120 and 200 candle requests to coalesce into 1 upstream call, got %d", stub.candleCalls.Load())
	}

	// Second call within TTL uses cache.
	if _, err := cached.Candles("XAU/USD", "15m", 120); err != nil {
		t.Fatal(err)
	}
	if stub.candleCalls.Load() != 1 {
		t.Fatalf("expected cache hit within TTL, got %d upstream calls", stub.candleCalls.Load())
	}

	// Advance past TTL -> refreshes upstream.
	now = now.Add(31 * time.Second)
	if _, err := cached.Candles("XAU/USD", "15m", 120); err != nil {
		t.Fatal(err)
	}
	if stub.candleCalls.Load() != 2 {
		t.Fatalf("expected cache expiry to trigger 2nd upstream call, got %d", stub.candleCalls.Load())
	}
}

func TestCachedProviderCachesQuotesAndSkipsErrors(t *testing.T) {
	stub := &stubCacheProvider{err: errors.New("rate limit")}
	now := time.Date(2026, 12, 6, 9, 0, 0, 0, time.UTC)
	cached := NewCachedProvider(stub, 30*time.Second).(*CachedProvider)
	cached.now = func() time.Time { return now }

	if _, err := cached.Quote("XAU/USD"); err == nil {
		t.Fatal("expected initial error")
	}
	stub.err = nil
	if _, err := cached.Quote("XAU/USD"); err != nil {
		t.Fatalf("expected recovery after error (errors must not be cached): %v", err)
	}
	if _, err := cached.Quote("XAU/USD"); err != nil {
		t.Fatal(err)
	}
	if stub.quoteCalls.Load() != 2 {
		t.Fatalf("expected 2 total quote calls (error + first success, then cache hit), got %d", stub.quoteCalls.Load())
	}
	now = now.Add(31 * time.Second)
	if _, err := cached.Quote("XAU/USD"); err != nil {
		t.Fatal(err)
	}
	if stub.quoteCalls.Load() != 3 {
		t.Fatalf("expected 3 total quote calls after TTL expiry, got %d", stub.quoteCalls.Load())
	}
}
