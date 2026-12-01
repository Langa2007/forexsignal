package market

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// AlphaVantage implements the Provider interface against the Alpha Vantage
// free-tier FX endpoints (globally accessible, no OANDA geo-restrictions).
//
// Intervals supported by the free tier:
//
//	1min · 5min · 15min · 30min · 60min  → FX_INTRADAY
//	daily                                → FX_DAILY
//	weekly                               → FX_WEEKLY
type AlphaVantage struct {
	key    string
	client *http.Client
}

func NewAlphaVantage(key string) *AlphaVantage {
	return &AlphaVantage{key: key, client: &http.Client{Timeout: 15 * time.Second}}
}

func (p *AlphaVantage) Name() string     { return "alphavantage" }
func (p *AlphaVantage) Configured() bool { return p.key != "" }

// Candles fetches OHLC candle data from Alpha Vantage.
// symbol must be in "FROM/TO" format, e.g. "EUR/USD".
// timeframe accepts: 1m, 5m, 15m, 30m, 1h, 4h, 1d.
func (p *AlphaVantage) Candles(symbol, timeframe string, limit int) ([]Candle, error) {
	if !p.Configured() {
		return nil, errors.New("Alpha Vantage API key not configured")
	}

	parts := strings.SplitN(strings.ToUpper(symbol), "/", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid symbol format %q; expected FROM/TO", symbol)
	}
	from, to := parts[0], parts[1]

	fn, interval, daily := avParams(timeframe)
	if fn == "" {
		return nil, fmt.Errorf("unsupported timeframe %q for Alpha Vantage", timeframe)
	}

	params := url.Values{
		"function":    {fn},
		"from_symbol": {from},
		"to_symbol":   {to},
		"apikey":      {p.key},
		"outputsize":  {"full"},
	}
	if !daily {
		params.Set("interval", interval)
	}

	resp, err := p.client.Get("https://www.alphavantage.co/query?" + params.Encode())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Alpha Vantage HTTP %s", resp.Status)
	}

	var raw map[string]json.RawMessage
	if err = json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}

	// Detect quota / error messages from AV.
	if note, ok := raw["Note"]; ok {
		var msg string
		_ = json.Unmarshal(note, &msg)
		return nil, fmt.Errorf("Alpha Vantage rate limit: %s", msg)
	}
	if info, ok := raw["Information"]; ok {
		var msg string
		_ = json.Unmarshal(info, &msg)
		return nil, fmt.Errorf("Alpha Vantage: %s", msg)
	}

	// Find the time-series key dynamically ("Time Series FX (15min)", "Time Series FX (Daily)", …)
	var tsKey string
	for k := range raw {
		if strings.HasPrefix(k, "Time Series") {
			tsKey = k
			break
		}
	}
	if tsKey == "" {
		return nil, errors.New("Alpha Vantage: no time series in response")
	}

	var series map[string]struct {
		Open  string `json:"1. open"`
		High  string `json:"2. high"`
		Low   string `json:"3. low"`
		Close string `json:"4. close"`
	}
	if err = json.Unmarshal(raw[tsKey], &series); err != nil {
		return nil, err
	}

	// Sort timestamps chronologically.
	timestamps := make([]string, 0, len(series))
	for k := range series {
		timestamps = append(timestamps, k)
	}
	sort.Strings(timestamps) // lexicographic == chronological for these formats

	// Keep only the last `limit` candles.
	if limit < 1 || limit > 5000 {
		limit = 200
	}
	if len(timestamps) > limit {
		timestamps = timestamps[len(timestamps)-limit:]
	}

	out := make([]Candle, 0, len(timestamps))
	for _, ts := range timestamps {
		v := series[ts]
		t, e := avParseTime(ts)
		if e != nil {
			continue
		}
		o, e1 := strconv.ParseFloat(v.Open, 64)
		h, e2 := strconv.ParseFloat(v.High, 64)
		l, e3 := strconv.ParseFloat(v.Low, 64)
		c, e4 := strconv.ParseFloat(v.Close, 64)
		if e1 != nil || e2 != nil || e3 != nil || e4 != nil {
			continue
		}
		out = append(out, Candle{
			Symbol:    symbol,
			Timeframe: timeframe,
			Time:      t,
			Open:      o,
			High:      h,
			Low:       l,
			Close:     c,
		})
	}
	return out, nil
}

// Quote returns the latest bid/ask for a symbol by using the most recent candle.
func (p *AlphaVantage) Quote(symbol string) (Quote, error) {
	cs, err := p.Candles(symbol, "1m", 2)
	if err != nil {
		// Fall back to daily close if 1m fails.
		cs, err = p.Candles(symbol, "1d", 2)
		if err != nil {
			return Quote{}, err
		}
	}
	if len(cs) == 0 {
		return Quote{}, errors.New("Alpha Vantage: empty candle response for quote")
	}
	c := cs[len(cs)-1]
	spread := c.Close * 0.0001 // 1 pip approximation
	return Quote{
		Symbol: symbol,
		Bid:    c.Close - spread/2,
		Ask:    c.Close + spread/2,
		Time:   c.Time,
		Source: p.Name(),
	}, nil
}

// avParams maps our internal timeframe codes to Alpha Vantage API parameters.
// Returns (function, interval, isDaily).
//
// NOTE: FX_INTRADAY is a premium endpoint on Alpha Vantage's free tier.
// Only FX_DAILY and FX_WEEKLY are available without a paid subscription.
// For intraday timeframes we return an empty fn so the caller (Chain) skips
// this provider and falls through to TwelveData or another intraday source.
func avParams(tf string) (fn, interval string, daily bool) {
	switch tf {
	case "1d":
		return "FX_DAILY", "", true
	case "1w":
		return "FX_WEEKLY", "", true
	default:
		// 1m, 5m, 15m, 30m, 1h, 4h — all require premium FX_INTRADAY.
		// Return empty fn so Candles() returns an error and the chain continues.
		return "", "", false
	}
}

func avParseTime(s string) (time.Time, error) {
	for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02"} {
		if t, e := time.ParseInLocation(layout, s, time.UTC); e == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("cannot parse Alpha Vantage timestamp %q", s)
}
