package market

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type OANDA struct {
	key, base, accountID string
	client               *http.Client
}

func NewOANDA(key, environment, accountID string) *OANDA {
	base := "https://api-fxpractice.oanda.com"
	if strings.EqualFold(environment, "live") {
		base = "https://api-fxtrade.oanda.com"
	}
	return &OANDA{key: key, base: base, accountID: accountID, client: &http.Client{Timeout: 12 * time.Second}}
}
func (p *OANDA) Name() string     { return "oanda" }
func (p *OANDA) Configured() bool { return p.key != "" }
func (p *OANDA) request(path string) (*http.Response, error) {
	if !p.Configured() {
		return nil, errors.New("OANDA API token not configured")
	}
	req, e := http.NewRequest(http.MethodGet, p.base+path, nil)
	if e != nil {
		return nil, e
	}
	req.Header.Set("Authorization", "Bearer "+p.key)
	return p.client.Do(req)
}
func (p *OANDA) Candles(symbol, tf string, limit int) ([]Candle, error) {
	gran, err := oandaGranularity(tf)
	if err != nil {
		return nil, err
	}
	if limit < 1 || limit > 5000 {
		limit = 200
	}
	instrument := strings.ReplaceAll(strings.ToUpper(symbol), "/", "_")
	path := "/v3/instruments/" + url.PathEscape(instrument) + "/candles?" + url.Values{"granularity": {gran}, "count": {strconv.Itoa(limit)}, "price": {"M"}}.Encode()
	resp, err := p.request(path)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("OANDA status %s", resp.Status)
	}
	var data struct {
		Candles []struct {
			Time     string  `json:"time"`
			Complete bool    `json:"complete"`
			Volume   float64 `json:"volume"`
			Mid      struct {
				O string `json:"o"`
				H string `json:"h"`
				L string `json:"l"`
				C string `json:"c"`
			} `json:"mid"`
		} `json:"candles"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}
	out := []Candle{}
	for _, v := range data.Candles {
		t, e := time.Parse(time.RFC3339Nano, v.Time)
		if e != nil {
			continue
		}
		o, e1 := strconv.ParseFloat(v.Mid.O, 64)
		h, e2 := strconv.ParseFloat(v.Mid.H, 64)
		l, e3 := strconv.ParseFloat(v.Mid.L, 64)
		c, e4 := strconv.ParseFloat(v.Mid.C, 64)
		if e1 != nil || e2 != nil || e3 != nil || e4 != nil {
			continue
		}
		out = append(out, Candle{Symbol: symbol, Timeframe: tf, Time: t, Open: o, High: h, Low: l, Close: c, Volume: v.Volume})
	}
	return out, nil
}
func (p *OANDA) Quote(symbol string) (Quote, error) {
	if p.accountID == "" {
		return Quote{}, errors.New("OANDA account ID required for pricing endpoint")
	}
	instrument := strings.ReplaceAll(strings.ToUpper(symbol), "/", "_")
	path := "/v3/accounts/" + url.PathEscape(p.accountID) + "/pricing?instruments=" + url.QueryEscape(instrument)
	resp, err := p.request(path)
	if err != nil {
		return Quote{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Quote{}, fmt.Errorf("OANDA pricing status %s", resp.Status)
	}
	var data struct {
		Prices []struct {
			Instrument string `json:"instrument"`
			Time       string `json:"time"`
			Bids       []struct {
				Price string `json:"price"`
			} `json:"bids"`
			Asks []struct {
				Price string `json:"price"`
			} `json:"asks"`
		} `json:"prices"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return Quote{}, err
	}
	if len(data.Prices) == 0 || len(data.Prices[0].Bids) == 0 || len(data.Prices[0].Asks) == 0 {
		return Quote{}, errors.New("OANDA returned no bid/ask")
	}
	bid, e1 := strconv.ParseFloat(data.Prices[0].Bids[0].Price, 64)
	ask, e2 := strconv.ParseFloat(data.Prices[0].Asks[0].Price, 64)
	t, _ := time.Parse(time.RFC3339Nano, data.Prices[0].Time)
	if e1 != nil || e2 != nil {
		return Quote{}, errors.New("invalid OANDA quote")
	}
	return Quote{Symbol: symbol, Bid: bid, Ask: ask, Time: t, Source: p.Name(), IsLive: true}, nil
}

func oandaGranularity(tf string) (string, error) {
	m := map[string]string{"1m": "M1", "5m": "M5", "15m": "M15", "30m": "M30", "1h": "H1", "4h": "H4", "1d": "D"}
	v, ok := m[tf]
	if !ok {
		return "", fmt.Errorf("unsupported timeframe %q", tf)
	}
	return v, nil
}
