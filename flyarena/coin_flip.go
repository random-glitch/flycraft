package flyarena

import (
	"errors"
	"math/rand/v2"

	"github.com/random-glitch/flycraft/body"
)

type randomSource interface {
	IntN(n int) int
	Float64() float64
}

type CoinFlip struct {
	source    randomSource
	holdTicks int
	remaining int
	input     body.Input
}

func NewCoinFlip(seed uint64, holdTicks int) (*CoinFlip, error) {
	if holdTicks <= 0 {
		return nil, errors.New("hold duration must be positive")
	}
	return &CoinFlip{
		source:    rand.New(rand.NewPCG(seed, 0)),
		holdTicks: holdTicks,
	}, nil
}

func newCoinFlip(source randomSource, holdTicks int) *CoinFlip {
	return &CoinFlip{source: source, holdTicks: holdTicks}
}

func (c *CoinFlip) Next() body.Input {
	if c.remaining == 0 {
		c.input = body.Input{
			Forward: float64(c.source.IntN(3) - 1),
			Left:    float64(c.source.IntN(3) - 1),
			Jump:    c.source.IntN(2) == 1,
			Sprint:  c.source.IntN(2) == 1,
			Yaw:     c.source.Float64() * 360,
		}
		c.remaining = c.holdTicks
	}
	c.remaining--
	return c.input
}
