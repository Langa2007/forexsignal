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

type TwelveData struct {
	key    string
	client *http.Client
}

func NewTwelveData(key string) *TwelveData {
	return &TwelveData{key: key, client: &http.Client{Timeout: 12 * time.Second}}
}
func (p *TwelveData) Name() string     { return "twelvedata" }
func (p *TwelveData) Configured() bool { return p.key != "" }
func (p *TwelveData) Candles(symbol, timeframe string, limit int) ([]Candle, error) {
	if !p.Configured() {
		return nil, errors.New("Twelve Data API key not configured")
	}
	interval, err := tdInterval(timeframe)
	if err != nil {
		return nil, err
	}
	if limit < 1 || limit > 5000 {
		limit = 200
	}
	u := "https://api.twelvedata.com/time_series?" + url.Values{"symbol": {strings.ReplaceAll(symbol, "/", "/")}, "interval": {interval}, "outputsize": {strconv.Itoa(limit)}, "timezone": {"UTC"}, "apikey": {p.key}}.Encode()
	req, _ := http.NewRequest(http.MethodGet, u, nil)
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("Twelve Data status %s", resp.Status)
	}
	var payload struct {
		Values []struct {
			Datetime string `json:"datetime"`
			Open     string `json:"open"`
			High     string `json:"high"`
			Low      string `json:"low"`
			Close    string `json:"close"`
			Volume   string `json:"volume"`
		} `json:"values"`
		Status  string `json:"status"`
		Message string `json:"message"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	if payload.Status == "error" {
		return nil, errors.New(payload.Message)
	}
	out := make([]Candle, 0, len(payload.Values))
	for _, v := range payload.Values {
		t, e := parseProviderTime(v.Datetime)
		if e != nil {
			continue
		}
		o, e1 := strconv.ParseFloat(v.Open, 64)
		h, e2 := strconv.ParseFloat(v.High, 64)
		l, e3 := strconv.ParseFloat(v.Low, 64)
		c, e4 := strconv.ParseFloat(v.Close, 64)
		vol, _ := strconv.ParseFloat(v.Volume, 64)
		if e1 != nil || e2 != nil || e3 != nil || e4 != nil {
			continue
		}
		out = append(out, Candle{Symbol: symbol, Timeframe: timeframe, Time: t, Open: o, High: h, Low: l, Close: c, Volume: vol})
	}
	// API commonly returns newest first; normalize to chronological order.
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, nil
}
func (p *TwelveData) Quote(symbol string) (Quote, error) {
	if !p.Configured() {
		return Quote{}, errors.New("Twelve Data API key not configured")
	}
	u := "https://api.twelvedata.com/quote?" + url.Values{"symbol": {symbol}, "apikey": {p.key}}.Encode()
	req, _ := http.NewRequest(http.MethodGet, u, nil)
	resp, err := p.client.Do(req)
	if err != nil {
		return Quote{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return Quote{}, fmt.Errorf("Twelve Data status %s", resp.Status)
	}
	var v struct {
		Bid      string `json:"bid"`
		Ask      string `json:"ask"`
		Close    string `json:"close"`
		Datetime string `json:"datetime"`
		Status   string `json:"status"`
		Message  string `json:"message"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&v); err != nil {
		return Quote{}, err
	}
	if v.Status == "error" {
		return Quote{}, errors.New(v.Message)
	}
	bid, _ := strconv.ParseFloat(v.Bid, 64)
	ask, _ := strconv.ParseFloat(v.Ask, 64)
	isLive := bid > 0 && ask >= bid
	if bid == 0 || ask == 0 {
		c, _ := strconv.ParseFloat(v.Close, 64)
		bid = c
		ask = c
	}
	t, _ := parseProviderTime(v.Datetime)
	return Quote{Symbol: symbol, Bid: bid, Ask: ask, Time: t, Source: p.Name(), IsLive: isLive}, nil
}
func tdInterval(tf string) (string, error) {
	m := map[string]string{"1m": "1min", "5m": "5min", "15m": "15min", "30m": "30min", "1h": "1h", "4h": "4h", "1d": "1day"}
	v, ok := m[tf]
	if !ok {
		return "", fmt.Errorf("unsupported timeframe %q", tf)
	}
	return v, nil
}
func parseProviderTime(s string) (time.Time, error) {
	for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02"} {
		if t, e := time.ParseInLocation(layout, s, time.UTC); e == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid provider datetime %q", s)
}
