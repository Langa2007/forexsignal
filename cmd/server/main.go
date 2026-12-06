package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/Langa2007/forex-signal-platform/internal/analysis"
	"github.com/Langa2007/forex-signal-platform/internal/api"
	"github.com/Langa2007/forex-signal-platform/internal/market"
	"github.com/Langa2007/forex-signal-platform/internal/store"
)

func main() {
	addr := env("API_ADDR", ":8080")

	// Build a provider chain: each real provider is tried in order.
	// DATA_PROVIDER controls which one is listed first (highest priority).
	// All configured providers participate as fallbacks — no synthetic demo data.
	//
	// Free-tier notes:
	//   - TwelveData:   800 req/day, full intraday OHLCV  ← recommended default
	//   - AlphaVantage: 25 req/day, intraday = premium only (free tier: daily only)
	//   - OANDA:        geo-restricted (not available in Kenya)
	av := market.NewAlphaVantage(os.Getenv("ALPHAVANTAGE_API_KEY"))
	td := market.NewTwelveData(os.Getenv("TWELVEDATA_API_KEY"))
	oa := market.NewOANDA(os.Getenv("OANDA_API_KEY"), os.Getenv("OANDA_ENVIRONMENT"), os.Getenv("OANDA_ACCOUNT_ID"))

	var chain []market.Provider
	switch strings.ToLower(env("DATA_PROVIDER", "twelvedata")) {
	case "oanda":
		chain = []market.Provider{oa, td, av}
	case "alphavantage":
		chain = []market.Provider{av, td}
	default: // twelvedata — full intraday, 800 req/day free
		chain = []market.Provider{td, av}
	}
	provider := market.Provider(market.NewChain(chain...))
	if cacheTTL := envDurationSeconds("MARKET_CACHE_TTL_SECONDS", 30); cacheTTL > 0 {
		provider = market.NewCachedProvider(provider, cacheTTL)
		log.Printf("market cache enabled (TTL %s)", cacheTTL)
	}

	var repository store.Repository = store.NewMemory()
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		if pg, err := store.NewPostgres(context.Background(), dsn); err == nil {
			repository = pg
			log.Println("PostgreSQL persistence enabled")
		} else {
			log.Printf("PostgreSQL unavailable; using memory store: %v", err)
		}
	}
	modelPath := env("MODEL_PATH", "python")
	models, modelErrors := analysis.LoadModels(modelPath)
	for _, err := range modelErrors {
		log.Printf("prediction model load warning: %v", err)
	}
	log.Printf("loaded %d prediction model(s)", models.Count())
	handler := api.New(provider, repository, models)
	server := &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		log.Printf("API listening on %s", addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdown)
}
func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envDurationSeconds(key string, fallbackSeconds int) time.Duration {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return time.Duration(fallbackSeconds) * time.Second
	}
	seconds, err := strconv.Atoi(raw)
	if err != nil {
		log.Printf("invalid %s=%q; using %ds", key, raw, fallbackSeconds)
		return time.Duration(fallbackSeconds) * time.Second
	}
	if seconds <= 0 {
		return 0
	}
	return time.Duration(seconds) * time.Second
}
