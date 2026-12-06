package api

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Langa2007/forex-signal-platform/internal/analysis"
	"github.com/Langa2007/forex-signal-platform/internal/market"
	"github.com/Langa2007/forex-signal-platform/internal/store"
)

type testProvider struct {
	candleCalls int
}

func (p *testProvider) Name() string     { return "test" }
func (p *testProvider) Configured() bool { return true }
func (p *testProvider) Candles(string, string, int) ([]market.Candle, error) {
	p.candleCalls++
	return nil, nil
}
func (p *testProvider) Quote(string) (market.Quote, error) {
	return market.Quote{}, nil
}

func TestMarketsIncludesGold(t *testing.T) {
	provider := &testProvider{}
	handler := New(provider, store.NewMemory(), &analysis.ModelSet{})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/markets", nil))

	var symbols []string
	if err := json.Unmarshal(response.Body.Bytes(), &symbols); err != nil {
		t.Fatal(err)
	}
	if len(symbols) == 0 || symbols[0] != "XAU/USD" {
		t.Fatalf("expected XAU/USD to be the default first market, got %v", symbols)
	}
}

func TestSignalDefaultsToXAUUSD(t *testing.T) {
	provider := &testProvider{}
	handler := New(provider, store.NewMemory(), &analysis.ModelSet{})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/signals?timeframe=15m", nil))
	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("want status %d, got %d", http.StatusUnprocessableEntity, response.Code)
	}
	if !strings.Contains(response.Body.String(), "XAU/USD on 15m") {
		t.Fatalf("expected default symbol XAU/USD in response, got %s", response.Body.String())
	}
}

func TestSignalWithoutModelReturnsAndLogsClearError(t *testing.T) {
	provider := &testProvider{}
	handler := New(provider, store.NewMemory(), &analysis.ModelSet{})
	var logs bytes.Buffer
	previousWriter := log.Writer()
	previousFlags := log.Flags()
	log.SetOutput(&logs)
	t.Cleanup(func() {
		log.SetOutput(previousWriter)
		log.SetFlags(previousFlags)
	})

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet,
		"/api/v1/signals?symbol=GBP/USD&timeframe=15m", nil))

	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("want status %d, got %d", http.StatusUnprocessableEntity, response.Code)
	}
	if !strings.Contains(response.Body.String(), "no trained prediction model available for GBP/USD on 15m") {
		t.Fatalf("response does not explain missing model: %s", response.Body.String())
	}
	if !strings.Contains(logs.String(), "prediction unavailable: no trained prediction model available for GBP/USD on 15m") {
		t.Fatalf("missing model error was not logged clearly: %s", logs.String())
	}
	if provider.candleCalls != 0 {
		t.Fatalf("expected no provider calls for unsupported model, got %d", provider.candleCalls)
	}
}
