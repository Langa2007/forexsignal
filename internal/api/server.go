package api

import (
	"encoding/json"
	"github.com/Langa2007/forex-signal-platform/internal/analysis"
	"github.com/Langa2007/forex-signal-platform/internal/market"
	"github.com/Langa2007/forex-signal-platform/internal/store"
	"net/http"
	"strconv"
	"time"
)

type Server struct {
	provider market.Provider
	repo     store.Repository
	demo     market.Provider
}

func New(p market.Provider, r store.Repository) http.Handler {
	s := &Server{provider: p, repo: r, demo: market.Demo{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /api/v1/markets", s.markets)
	mux.HandleFunc("GET /api/v1/market", s.market)
	mux.HandleFunc("GET /api/v1/signals", s.signal)
	mux.HandleFunc("GET /api/v1/signals/latest", s.latest)
	mux.HandleFunc("GET /api/v1/providers", s.providers)
	return cors(mux)
}
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	write(w, 200, map[string]any{"status": "ok", "time": time.Now().UTC()})
}
func (s *Server) markets(w http.ResponseWriter, r *http.Request) {
	write(w, 200, []string{"EUR/USD", "GBP/USD", "USD/JPY", "AUD/USD", "USD/CAD", "EUR/GBP", "USD/CHF", "NZD/USD"})
}
func (s *Server) providers(w http.ResponseWriter, r *http.Request) {
	write(w, 200, map[string]any{"selected": s.provider.Name(), "configured": s.provider.Configured(), "fallback": "demo (synthetic; not tradable)"})
}
func (s *Server) market(w http.ResponseWriter, r *http.Request) {
	symbol := r.URL.Query().Get("symbol")
	if symbol == "" {
		symbol = "EUR/USD"
	}
	tf := r.URL.Query().Get("timeframe")
	if tf == "" {
		tf = "15m"
	}
	n, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if n < 1 || n > 500 {
		n = 200
	}
	p := s.provider
	source := p.Name()
	cs, err := p.Candles(symbol, tf, n)
	if err != nil {
		p = s.demo
		source = "demo"
		cs, err = p.Candles(symbol, tf, n)
	}
	if err != nil {
		writeError(w, 502, err.Error())
		return
	}
	write(w, 200, map[string]any{"symbol": symbol, "timeframe": tf, "source": source, "synthetic": source == "demo", "candles": cs})
}
func (s *Server) signal(w http.ResponseWriter, r *http.Request) {
	symbol := r.URL.Query().Get("symbol")
	if symbol == "" {
		symbol = "EUR/USD"
	}
	strategy := r.URL.Query().Get("strategy")
	if strategy == "" {
		strategy = "day"
	}
	tf := r.URL.Query().Get("timeframe")
	if tf == "" {
		tf = "15m"
	}
	cs, err := s.provider.Candles(symbol, tf, 200)
	source := s.provider.Name()
	if err != nil {
		cs, err = s.demo.Candles(symbol, tf, 200)
		source = "demo"
	}
	if err != nil {
		writeError(w, 502, err.Error())
		return
	}
	q, _ := s.provider.Quote(symbol)
	if source == "demo" {
		q, _ = s.demo.Quote(symbol)
	}
	sig, err := analysis.Generate(symbol, strategy, tf, source, cs, q)
	if err != nil {
		writeError(w, 400, err.Error())
		return
	}
	if source == "demo" {
		sig.Status = "demo_only"
		sig.Confidence = 0.5
	}
	// Reject stale provider candles instead of presenting them as actionable analysis.
	if source != "demo" && time.Since(sig.DataTimestamp) > staleLimit(tf) {
		sig.Direction = "NO_TRADE"
		sig.Confidence = 0.5
		sig.Status = "stale_data"
		sig.Entry, sig.StopLoss, sig.TakeProfit, sig.RiskReward = sig.Entry, sig.Entry, sig.Entry, 0
		sig.Reasons = append(sig.Reasons, "latest provider candle is stale; wait for fresh market data")
	}
	_ = s.repo.SaveSignal(r.Context(), sig)
	write(w, 200, sig)
}
func (s *Server) latest(w http.ResponseWriter, r *http.Request) {
	n, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if n < 1 {
		n = 20
	}
	v, e := s.repo.LatestSignals(r.Context(), n)
	if e != nil {
		writeError(w, 500, e.Error())
		return
	}
	write(w, 200, v)
}
func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, msg string) {
	write(w, status, map[string]string{"error": msg})
}
func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(204)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func staleLimit(tf string) time.Duration {
	switch tf {
	case "1m":
		return 5 * time.Minute
	case "5m":
		return 15 * time.Minute
	case "15m":
		return 45 * time.Minute
	case "30m":
		return 90 * time.Minute
	case "1h":
		return 3 * time.Hour
	case "4h":
		return 12 * time.Hour
	case "1d":
		return 48 * time.Hour
	default:
		return 15 * time.Minute
	}
}
