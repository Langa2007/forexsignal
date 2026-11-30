// Package execution defines a deliberately guarded execution boundary. This release
// ships only a paper adapter; live trading must be separately reviewed and implemented.
package execution

import (
	"context"
	"errors"
	"github.com/Langa2007/forex-signal-platform/internal/analysis"
)

type Order struct {
	Signal analysis.Signal
	Units  float64
}
type Broker interface {
	Submit(context.Context, Order) (string, error)
}
type Paper struct{}

func (Paper) Submit(_ context.Context, o Order) (string, error) {
	if o.Units <= 0 {
		return "", errors.New("units must be positive")
	}
	if o.Signal.Direction != "BUY" && o.Signal.Direction != "SELL" {
		return "", errors.New("only directional signals can be paper submitted")
	}
	return "PAPER-" + o.Signal.ID, nil
}
func LiveTradingAllowed() bool { return false }
