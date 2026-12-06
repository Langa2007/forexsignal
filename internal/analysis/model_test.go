package analysis

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Langa2007/forex-signal-platform/internal/market"
)

func TestModelPredictsNextCandleProbability(t *testing.T) {
	weights := make([]float64, len(modelFeatures))
	weights[0] = 100
	layer := denseLayer{Weights: [][]float64{weights}, Bias: []float64{0}}
	data, err := json.Marshal(modelFile{
		Version:     1,
		Symbol:      "EUR/USD",
		Timeframe:   "15m",
		Features:    modelFeatures,
		ScalerMean:  make([]float64, len(modelFeatures)),
		ScalerScale: ones(len(modelFeatures)),
		Layers:      []denseLayer{layer},
	})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "model.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	model, err := LoadModel(path)
	if err != nil {
		t.Fatal(err)
	}
	probability, err := model.Predict("EUR/USD", "15m", risingCandles(30))
	if err != nil {
		t.Fatal(err)
	}
	if probability <= .5 || probability >= 1 {
		t.Fatalf("want probability between 0.5 and 1, got %v", probability)
	}
}

func TestModelRejectsDifferentPairOrTimeframe(t *testing.T) {
	model := &Model{symbol: "EUR/USD", timeframe: "15m"}
	if _, err := model.Predict("GBP/USD", "15m", risingCandles(30)); err == nil {
		t.Fatal("expected pair mismatch error")
	}
	if _, err := model.Predict("EUR/USD", "1h", risingCandles(30)); err == nil {
		t.Fatal("expected timeframe mismatch error")
	}
}

func TestLoadModelRejectsFeatureMismatch(t *testing.T) {
	features := append([]string(nil), modelFeatures...)
	features[0] = "unexpected"
	data, err := json.Marshal(modelFile{
		Version:     1,
		Symbol:      "EUR/USD",
		Timeframe:   "15m",
		Features:    features,
		ScalerMean:  make([]float64, len(modelFeatures)),
		ScalerScale: ones(len(modelFeatures)),
		Layers:      []denseLayer{{Weights: [][]float64{make([]float64, len(modelFeatures))}, Bias: []float64{0}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "model.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadModel(path); err == nil {
		t.Fatal("expected feature mismatch error")
	}
}

func TestLoadModelsDiscoversSiblingModels(t *testing.T) {
	dir := t.TempDir()
	for _, symbol := range []string{"EUR/USD", "XAU/USD"} {
		filename := "model.json"
		if symbol == "XAU/USD" {
			filename = "model_XAUUSD_15m.json"
		}
		writeTestModel(t, filepath.Join(dir, filename), symbol)
	}

	models, errs := LoadModels(filepath.Join(dir, "model.json"))
	if len(errs) != 0 {
		t.Fatalf("unexpected model load errors: %v", errs)
	}
	if models.Count() != 2 {
		t.Fatalf("want 2 models, got %d", models.Count())
	}
	if !models.HasModel("EUR/USD", "15m") || !models.HasModel("XAU/USD", "15m") {
		t.Fatal("expected EUR/USD and XAU/USD models to load")
	}
	if models.HasModel("GBP/USD", "15m") {
		t.Fatal("unexpected GBP/USD model")
	}
}

func TestGenerateUsesModelProbability(t *testing.T) {
	signal, err := Generate("EUR/USD", "15m", "test", risingCandles(30), market.Quote{}, .7)
	if err != nil {
		t.Fatal(err)
	}
	if signal.Direction != "UP" || signal.PredictedUpProbability != .7 || signal.ForecastHorizon != "next_candle" {
		t.Fatalf("unexpected prediction: %+v", signal)
	}
	if signal.Status != "prediction_only" {
		t.Fatalf("want prediction_only status, got %q", signal.Status)
	}
}

func TestGenerateUsesFreshQuoteAsCurrentPrice(t *testing.T) {
	quoteTime := time.Now().UTC()
	signal, err := Generate("XAU/USD", "15m", "twelvedata", risingCandles(30), market.Quote{
		Bid: 3790.4, Ask: 3790.6, Time: quoteTime, Source: "twelvedata", IsLive: true,
	}, .46)
	if err != nil {
		t.Fatal(err)
	}
	if signal.CurrentPrice != 3790.5 || !signal.CurrentPriceIsQuote || signal.CurrentPriceSource != "twelvedata" {
		t.Fatalf("unexpected current quote: %+v", signal)
	}
	if signal.Direction != "NO_TRADE" {
		t.Fatalf("want NO_TRADE, got %q", signal.Direction)
	}
}

func TestGenerateFallsBackWhenQuoteIsStaleOrIndicative(t *testing.T) {
	candles := risingCandles(30)
	for _, quote := range []market.Quote{
		{Bid: 3790.4, Ask: 3790.6, Time: time.Now().Add(-time.Hour), Source: "twelvedata", IsLive: true},
		{Bid: 3790.5, Ask: 3790.5, Time: time.Now(), Source: "twelvedata"},
	} {
		signal, err := Generate("XAU/USD", "15m", "twelvedata", candles, quote, .46)
		if err != nil {
			t.Fatal(err)
		}
		if signal.CurrentPriceIsQuote || signal.CurrentPrice != candles[len(candles)-1].Close {
			t.Fatalf("expected candle close fallback, got %+v", signal)
		}
	}
}

func writeTestModel(t *testing.T, path, symbol string) {
	t.Helper()
	data, err := json.Marshal(modelFile{
		Version:     1,
		Symbol:      symbol,
		Timeframe:   "15m",
		Features:    modelFeatures,
		ScalerMean:  make([]float64, len(modelFeatures)),
		ScalerScale: ones(len(modelFeatures)),
		Layers:      []denseLayer{{Weights: [][]float64{make([]float64, len(modelFeatures))}, Bias: []float64{0}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func risingCandles(count int) []market.Candle {
	candles := make([]market.Candle, count)
	for i := range candles {
		closePrice := 1 + float64(i)*.001
		candles[i] = market.Candle{
			Time:  time.Date(2026, 1, 1, 0, i, 0, 0, time.UTC),
			High:  closePrice + .0005,
			Low:   closePrice - .0005,
			Close: closePrice,
		}
	}
	return candles
}

func ones(count int) []float64 {
	values := make([]float64, count)
	for i := range values {
		values[i] = 1
	}
	return values
}

func TestGenerateRejectsInvalidProbability(t *testing.T) {
	_, err := Generate("EUR/USD", "15m", "test", risingCandles(30), market.Quote{}, math.NaN())
	if err == nil {
		t.Fatal("expected invalid probability error")
	}
}
