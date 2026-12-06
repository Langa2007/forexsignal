package analysis

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Langa2007/forex-signal-platform/internal/market"
)

var modelFeatures = []string{"return_1", "return_3", "ema_9_dist", "ema_21_dist", "rsi_14", "range_pct"}

type denseLayer struct {
	Weights [][]float64 `json:"weights"`
	Bias    []float64   `json:"bias"`
}

type modelFile struct {
	Version     int          `json:"version"`
	Symbol      string       `json:"symbol"`
	Timeframe   string       `json:"timeframe"`
	Features    []string     `json:"features"`
	ScalerMean  []float64    `json:"scaler_mean"`
	ScalerScale []float64    `json:"scaler_scale"`
	Layers      []denseLayer `json:"layers"`
}

type Model struct {
	symbol      string
	timeframe   string
	scalerMean  []float64
	scalerScale []float64
	layers      []denseLayer
}

type ModelSet struct {
	byKey map[string]*Model
}

func LoadModels(path string) (*ModelSet, []error) {
	models := &ModelSet{byKey: map[string]*Model{}}
	info, err := os.Stat(path)
	if err != nil {
		return models, []error{fmt.Errorf("inspect prediction model path %q: %w", path, err)}
	}

	var paths []string
	if info.IsDir() {
		paths, err = filepath.Glob(filepath.Join(path, "*.json"))
		if err != nil {
			return models, []error{fmt.Errorf("find prediction models in %q: %w", path, err)}
		}
	} else {
		paths = []string{path}
		siblings, globErr := filepath.Glob(filepath.Join(filepath.Dir(path), "model*.json"))
		if globErr != nil {
			return models, []error{fmt.Errorf("find prediction model siblings for %q: %w", path, globErr)}
		}
		paths = append(paths, siblings...)
	}

	paths = uniqueSorted(paths)
	var loadErrors []error
	for _, modelPath := range paths {
		model, err := LoadModel(modelPath)
		if err != nil {
			loadErrors = append(loadErrors, err)
			continue
		}
		key := modelKey(model.symbol, model.timeframe)
		if _, exists := models.byKey[key]; exists {
			loadErrors = append(loadErrors, fmt.Errorf("duplicate prediction model for %s %s at %q", model.symbol, model.timeframe, modelPath))
			continue
		}
		models.byKey[key] = model
	}
	if len(paths) == 0 {
		loadErrors = append(loadErrors, fmt.Errorf("no JSON prediction models found at %q", path))
	}
	return models, loadErrors
}

func (s *ModelSet) Count() int {
	if s == nil {
		return 0
	}
	return len(s.byKey)
}

func (s *ModelSet) HasModel(symbol, timeframe string) bool {
	if s == nil {
		return false
	}
	_, ok := s.byKey[modelKey(symbol, timeframe)]
	return ok
}

func (s *ModelSet) Predict(symbol, timeframe string, candles []market.Candle) (float64, error) {
	if s == nil {
		return 0, errors.New("no prediction models are loaded")
	}
	model, ok := s.byKey[modelKey(symbol, timeframe)]
	if !ok {
		return 0, fmt.Errorf("no trained prediction model available for %s on %s", symbol, timeframe)
	}
	return model.Predict(symbol, timeframe, candles)
}

func modelKey(symbol, timeframe string) string {
	return strings.ToUpper(strings.TrimSpace(symbol)) + "|" + timeframe
}

func uniqueSorted(paths []string) []string {
	sort.Strings(paths)
	unique := paths[:0]
	for _, path := range paths {
		if len(unique) == 0 || unique[len(unique)-1] != path {
			unique = append(unique, path)
		}
	}
	return unique
}

func LoadModel(path string) (*Model, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read prediction model %q: %w", path, err)
	}
	var file modelFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("decode prediction model %q: %w", path, err)
	}
	if file.Version != 1 {
		return nil, fmt.Errorf("unsupported prediction model version %d", file.Version)
	}
	if file.Symbol == "" || file.Timeframe == "" {
		return nil, errors.New("prediction model must specify symbol and timeframe")
	}
	if len(file.Features) != len(modelFeatures) {
		return nil, fmt.Errorf("prediction model has %d features; want %d", len(file.Features), len(modelFeatures))
	}
	for i, feature := range modelFeatures {
		if file.Features[i] != feature {
			return nil, fmt.Errorf("prediction model feature %d is %q; want %q", i, file.Features[i], feature)
		}
	}
	if len(file.ScalerMean) != len(modelFeatures) || len(file.ScalerScale) != len(modelFeatures) {
		return nil, errors.New("prediction model scaler dimensions do not match its features")
	}
	for i := range file.ScalerMean {
		if !finite(file.ScalerMean[i]) || !finite(file.ScalerScale[i]) || file.ScalerScale[i] <= 0 {
			return nil, fmt.Errorf("prediction model has invalid scaler value at feature %d", i)
		}
	}
	if len(file.Layers) == 0 {
		return nil, errors.New("prediction model has no layers")
	}
	inputSize := len(modelFeatures)
	for i, layer := range file.Layers {
		if len(layer.Weights) == 0 || len(layer.Bias) != len(layer.Weights) {
			return nil, fmt.Errorf("prediction model layer %d has invalid dimensions", i)
		}
		for row, weights := range layer.Weights {
			if len(weights) != inputSize {
				return nil, fmt.Errorf("prediction model layer %d row %d has %d weights; want %d", i, row, len(weights), inputSize)
			}
			for _, weight := range weights {
				if !finite(weight) {
					return nil, fmt.Errorf("prediction model layer %d contains a non-finite weight", i)
				}
			}
			if !finite(layer.Bias[row]) {
				return nil, fmt.Errorf("prediction model layer %d contains a non-finite bias", i)
			}
		}
		inputSize = len(layer.Weights)
	}
	if inputSize != 1 {
		return nil, fmt.Errorf("prediction model output has %d values; want 1", inputSize)
	}

	return &Model{
		symbol:      file.Symbol,
		timeframe:   file.Timeframe,
		scalerMean:  file.ScalerMean,
		scalerScale: file.ScalerScale,
		layers:      file.Layers,
	}, nil
}

func (m *Model) Predict(symbol, timeframe string, candles []market.Candle) (float64, error) {
	if m == nil {
		return 0, errors.New("prediction model is not loaded")
	}
	if modelKey(symbol, timeframe) != modelKey(m.symbol, m.timeframe) {
		return 0, fmt.Errorf("loaded model supports %s %s only; requested %s %s", m.symbol, m.timeframe, symbol, timeframe)
	}
	features, err := predictionFeatures(candles)
	if err != nil {
		return 0, err
	}
	for i := range features {
		features[i] = (features[i] - m.scalerMean[i]) / m.scalerScale[i]
	}
	for i, layer := range m.layers {
		output := make([]float64, len(layer.Weights))
		for row, weights := range layer.Weights {
			value := layer.Bias[row]
			for col, weight := range weights {
				value += weight * features[col]
			}
			if i < len(m.layers)-1 && value < 0 {
				value = 0
			}
			output[row] = value
		}
		features = output
	}
	logit := features[0]
	if logit >= 0 {
		return 1 / (1 + math.Exp(-logit)), nil
	}
	exp := math.Exp(logit)
	return exp / (1 + exp), nil
}

func predictionFeatures(candles []market.Candle) ([]float64, error) {
	if len(candles) < 30 {
		return nil, fmt.Errorf("need at least 30 candles; received %d", len(candles))
	}
	closes := make([]float64, len(candles))
	for i, candle := range candles {
		if !finite(candle.Close) || candle.Close <= 0 || !finite(candle.High) || !finite(candle.Low) {
			return nil, fmt.Errorf("invalid candle values at index %d", i)
		}
		if candle.High < candle.Low {
			return nil, fmt.Errorf("candle high is below low at index %d", i)
		}
		if i > 0 && !candles[i-1].Time.IsZero() && !candle.Time.IsZero() && candle.Time.Before(candles[i-1].Time) {
			return nil, fmt.Errorf("candles are not chronological at index %d", i)
		}
		closes[i] = candle.Close
	}
	last := candles[len(candles)-1]
	rsi := RSI(closes, 14)
	ema9 := EMA(closes, 9)
	ema21 := EMA(closes, 21)
	if ema9 == 0 || ema21 == 0 {
		return nil, errors.New("invalid zero EMA in prediction features")
	}
	features := []float64{
		(closes[len(closes)-1] - closes[len(closes)-2]) / closes[len(closes)-2],
		(closes[len(closes)-1] - closes[len(closes)-4]) / closes[len(closes)-4],
		(last.Close - ema9) / ema9,
		(last.Close - ema21) / ema21,
		rsi,
		(last.High - last.Low) / last.Close,
	}
	for i, feature := range features {
		if !finite(feature) {
			return nil, fmt.Errorf("invalid prediction feature %q", modelFeatures[i])
		}
	}
	return features, nil
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
