package flybody

import (
	"context"
	"fmt"
	"math"

	"github.com/random-glitch/flycraft/flyclient"
	"github.com/random-glitch/flycraft/senses"
)

type Side uint8

const (
	SideLeft Side = iota
	SideRight
)

type Signal uint8

const (
	SignalSight Signal = iota
	SignalLooming
	SignalTouch
)

type Channel struct {
	Kind   senses.Kind
	Side   Side
	Signal Signal
	Group  int
	Gain   float64
}

type AppetiteTable [senses.KindCount]float64

type ChannelMapper struct {
	channels  []Channel
	appetites AppetiteTable
}

func NewChannelMapper(appetites AppetiteTable, channels []Channel) (*ChannelMapper, error) {
	for kind, appetite := range appetites {
		if !finiteNonNegative(appetite) {
			return nil, fmt.Errorf("flybody: appetite for kind %d must be finite and non-negative", kind)
		}
	}
	cloned := append([]Channel(nil), channels...)
	for index, channel := range cloned {
		if channel.Kind >= senses.KindCount {
			return nil, fmt.Errorf("flybody: channel %d has invalid kind %d", index, channel.Kind)
		}
		if channel.Side != SideLeft && channel.Side != SideRight {
			return nil, fmt.Errorf("flybody: channel %d has invalid side %d", index, channel.Side)
		}
		if channel.Signal != SignalSight && channel.Signal != SignalLooming && channel.Signal != SignalTouch {
			return nil, fmt.Errorf("flybody: channel %d has invalid signal %d", index, channel.Signal)
		}
		if channel.Group <= 0 || channel.Group >= flyclient.MaxGroups {
			return nil, fmt.Errorf("flybody: channel %d group %d must be in 1..%d", index, channel.Group, flyclient.MaxGroups-1)
		}
		if !finiteNonNegative(channel.Gain) {
			return nil, fmt.Errorf("flybody: channel %d gain must be finite and non-negative", index)
		}
	}
	return &ChannelMapper{channels: cloned, appetites: appetites}, nil
}

func (m *ChannelMapper) Strengths(reading senses.Reading) ([]float64, error) {
	if m == nil {
		return nil, fmt.Errorf("flybody: nil channel mapper")
	}
	strengths := make([]float64, flyclient.MaxGroups)
	for index, channel := range m.channels {
		signal := reading.Right[channel.Kind]
		if channel.Side == SideLeft {
			signal = reading.Left[channel.Kind]
		}
		var value float64
		switch channel.Signal {
		case SignalSight:
			value = signal.Sight
		case SignalLooming:
			value = signal.Looming
		case SignalTouch:
			if signal.Touch {
				value = 1
			}
		default:
			return nil, fmt.Errorf("flybody: channel %d has invalid signal", index)
		}
		if !finiteNonNegative(value) {
			return nil, fmt.Errorf("flybody: channel %d signal must be finite and non-negative", index)
		}
		contribution := value * channel.Gain * m.appetites[channel.Kind]
		if !finiteNonNegative(contribution) {
			return nil, fmt.Errorf("flybody: channel %d contribution must be finite and non-negative", index)
		}
		strengths[channel.Group] += contribution
		if !finiteNonNegative(strengths[channel.Group]) {
			return nil, fmt.Errorf("flybody: input group %d strength must be finite and non-negative", channel.Group)
		}
	}
	strengths[0] = 0
	for group, strength := range strengths {
		if _, err := flyclient.StrengthToUnits(strength); err != nil {
			return nil, fmt.Errorf("flybody: input group %d: %w", group, err)
		}
	}
	return strengths, nil
}

func Connect(ctx context.Context, addr string, config flyclient.Config) (*flyclient.Client, error) {
	if len(config.Groups) != 0 && len(config.Groups[0]) != 0 {
		return nil, fmt.Errorf("flybody: input group 0 must have an empty cell list at connect")
	}
	return flyclient.Connect(ctx, addr, config)
}

func finiteNonNegative(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && value >= 0
}
