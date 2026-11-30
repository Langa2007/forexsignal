package analysis

import "testing"

func TestRSIFlat(t *testing.T) {
	v := RSI([]float64{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}, 14)
	if v != 50 {
		t.Fatalf("want 50 got %v", v)
	}
}
func TestEMA(t *testing.T) {
	v := EMA([]float64{1, 2, 3, 4, 5}, 3)
	if v <= 3 {
		t.Fatalf("expected rising EMA, got %v", v)
	}
}
