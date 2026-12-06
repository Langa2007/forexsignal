package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/Langa2007/forex-signal-platform/internal/analysis"
	"github.com/Langa2007/forex-signal-platform/internal/market"
	"github.com/Langa2007/forex-signal-platform/internal/store"
)

type Server struct {
	provider market.Provider
	repo     store.Repository
	models   *analysis.ModelSet
}

func New(p market.Provider, r store.Repository, models *analysis.ModelSet) http.Handler {
	s := &Server{provider: p, repo: r, models: models}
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
	write(w, 200, map[string]any{"status": "ok", "prediction_model_count": s.models.Count(), "time": time.Now().UTC()})
}
func (s *Server) markets(w http.ResponseWriter, r *http.Request) {
	// Major pairs reliably available on Alpha Vantage and TwelveData free tiers.
	write(w, 200, []string{
		"XAU/USD", "EUR/USD", "GBP/USD", "USD/JPY", "AUD/USD", "USD/CAD",
		"EUR/GBP", "USD/CHF", "NZD/USD", "EUR/JPY", "GBP/JPY",
		"USD/ZAR", "EUR/ZAR",
	})
}
func (s *Server) providers(w http.ResponseWriter, r *http.Request) {
	write(w, 200, map[string]any{
		"active":     s.provider.Name(),
		"configured": s.provider.Configured(),
	})
}
func (s *Server) market(w http.ResponseWriter, r *http.Request) {
	symbol := r.URL.Query().Get("symbol")
	if symbol == "" {
		symbol = "XAU/USD"
	}
	tf := r.URL.Query().Get("timeframe")
	if tf == "" {
		tf = "15m"
	}
	n, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if n < 1 || n > 500 {
		n = 200
	}
	cs, err := s.provider.Candles(symbol, tf, n)
	if err != nil {
		log.Printf("market data unavailable for %s %s: %v", symbol, tf, err)
		writeError(w, 502, err.Error())
		return
	}
	write(w, 200, map[string]any{
		"symbol":    symbol,
		"timeframe": tf,
		"source":    s.provider.Name(),
		"synthetic": false,
		"candles":   cs,
	})
}
func (s *Server) signal(w http.ResponseWriter, r *http.Request) {
	symbol := r.URL.Query().Get("symbol")
	if symbol == "" {
		symbol = "XAU/USD"
	}
	tf := r.URL.Query().Get("timeframe")
	if tf == "" {
		tf = "15m"
	}
	if !s.models.HasModel(symbol, tf) {
		err := fmt.Errorf("no trained prediction model available for %s on %s; select a pair/timeframe with a trained model or train one", symbol, tf)
		log.Printf("prediction unavailable: %v", err)
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	cs, err := s.provider.Candles(symbol, tf, 200)
	if err != nil {
		log.Printf("signal market data unavailable for %s %s: %v", symbol, tf, err)
		writeError(w, 502, "market data unavailable: "+err.Error())
		return
	}
	q, quoteErr := s.provider.Quote(symbol)
	if quoteErr != nil {
		log.Printf("live quote unavailable for %s: %v; displaying last candle close", symbol, quoteErr)
	}
	probabilityUp, err := s.models.Predict(symbol, tf, cs)
	if err != nil {
		log.Printf("prediction failed for %s %s: %v", symbol, tf, err)
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	sig, err := analysis.Generate(symbol, tf, s.provider.Name(), cs, q, probabilityUp)
	if err != nil {
		writeError(w, 400, err.Error())
		return
	}
	// Reject stale candles — no signal is better than a wrong signal.
	if time.Since(sig.DataTimestamp) > staleLimit(tf) {
		sig.Direction = "NO_TRADE"
		sig.Confidence = 0
		sig.Status = "stale_data"
		sig.StopLoss, sig.TakeProfit, sig.RiskReward = sig.Entry, sig.Entry, 0
		sig.Reasons = append(sig.Reasons, "latest candle is stale; wait for a fresh market feed")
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
