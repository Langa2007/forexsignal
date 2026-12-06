package market

import (
	"strings"
	"sync"
	"time"
)

type candleCacheEntry struct {
	candles    []Candle
	fetchLimit int
	expiresAt  time.Time
}

type quoteCacheEntry struct {
	quote     Quote
	expiresAt time.Time
}

type flight[T any] struct {
	done chan struct{}
	val  T
	err  error
}

// CachedProvider wraps a Provider with an in-memory TTL cache and in-flight
// request deduplication so concurrent or repeated requests stay within free-tier
// provider rate limits. Errors are never cached.
type CachedProvider struct {
	inner       Provider
	ttl         time.Duration
	now         func() time.Time
	mu          sync.Mutex
	candles     map[string]candleCacheEntry
	quotes      map[string]quoteCacheEntry
	candleCalls map[string]*flight[[]Candle]
	quoteCalls  map[string]*flight[Quote]
}

// NewCachedProvider wraps inner with a TTL cache. If ttl <= 0, inner is returned unwrapped.
func NewCachedProvider(inner Provider, ttl time.Duration) Provider {
	if ttl <= 0 {
		return inner
	}
	return &CachedProvider{
		inner:       inner,
		ttl:         ttl,
		now:         time.Now,
		candles:     map[string]candleCacheEntry{},
		quotes:      map[string]quoteCacheEntry{},
		candleCalls: map[string]*flight[[]Candle]{},
		quoteCalls:  map[string]*flight[Quote]{},
	}
}

func (c *CachedProvider) Name() string     { return c.inner.Name() }
func (c *CachedProvider) Configured() bool { return c.inner.Configured() }

func (c *CachedProvider) Candles(symbol, timeframe string, limit int) ([]Candle, error) {
	if limit < 1 || limit > 5000 {
		limit = 200
	}
	// Normalize fetch size to at least 200 so parallel /market (120) and /signals (200)
	// requests share a single upstream provider call.
	fetchLimit := limit
	if fetchLimit < 200 {
		fetchLimit = 200
	}
	key := strings.ToUpper(strings.TrimSpace(symbol)) + "|" + timeframe

	var inFlight *flight[[]Candle]
	for {
		c.mu.Lock()
		if entry, ok := c.candles[key]; ok && c.now().Before(entry.expiresAt) && entry.fetchLimit >= limit {
			out := tailCandles(entry.candles, limit)
			c.mu.Unlock()
			return out, nil
		}
		if f, ok := c.candleCalls[key]; ok {
			inFlight = f
			c.mu.Unlock()
			<-inFlight.done
			if inFlight.err != nil {
				return nil, inFlight.err
			}
			if len(inFlight.val) >= limit || fetchLimit <= 200 {
				return tailCandles(inFlight.val, limit), nil
			}
			continue
		}
		break
	}

	call := &flight[[]Candle]{done: make(chan struct{})}
	c.candleCalls[key] = call
	c.mu.Unlock()

	cs, err := c.inner.Candles(symbol, timeframe, fetchLimit)

	c.mu.Lock()
	delete(c.candleCalls, key)
	if err == nil && len(cs) > 0 {
		stored := make([]Candle, len(cs))
		copy(stored, cs)
		c.candles[key] = candleCacheEntry{
			candles:    stored,
			fetchLimit: fetchLimit,
			expiresAt:  c.now().Add(c.ttl),
		}
		call.val = stored
	}
	call.err = err
	close(call.done)
	c.mu.Unlock()

	if err != nil {
		return nil, err
	}
	return tailCandles(cs, limit), nil
}

func (c *CachedProvider) Quote(symbol string) (Quote, error) {
	key := strings.ToUpper(strings.TrimSpace(symbol))

	c.mu.Lock()
	if entry, ok := c.quotes[key]; ok && c.now().Before(entry.expiresAt) {
		q := entry.quote
		c.mu.Unlock()
		return q, nil
	}
	if inFlight, ok := c.quoteCalls[key]; ok {
		c.mu.Unlock()
		<-inFlight.done
		return inFlight.val, inFlight.err
	}
	call := &flight[Quote]{done: make(chan struct{})}
	c.quoteCalls[key] = call
	c.mu.Unlock()

	q, err := c.inner.Quote(symbol)

	c.mu.Lock()
	delete(c.quoteCalls, key)
	if err == nil {
		c.quotes[key] = quoteCacheEntry{
			quote:     q,
			expiresAt: c.now().Add(c.ttl),
		}
		call.val = q
	}
	call.err = err
	close(call.done)
	c.mu.Unlock()

	return q, err
}

func tailCandles(cs []Candle, limit int) []Candle {
	if len(cs) == 0 {
		return nil
	}
	start := len(cs) - limit
	if start < 0 {
		start = 0
	}
	out := make([]Candle, len(cs)-start)
	copy(out, cs[start:])
	return out
}
