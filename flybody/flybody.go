package flybody

import (
	"context"
	"fmt"

	"github.com/random-glitch/flycraft/body"
	"github.com/random-glitch/flycraft/flyclient"
	"github.com/random-glitch/flycraft/senses"
)

type Brain interface {
	Tick(context.Context, flyclient.Tick) (flyclient.Response, error)
}

type Recorder interface {
	WriteTick(flyclient.Tick, flyclient.Response, map[string]any) error
}

type World interface {
	senses.World
	body.World
}

type MotorTranslator func(flyclient.Response, float64) (body.Input, error)

type Frame struct {
	Input   senses.Input
	Learn   bool
	Forget  bool
	NewLife bool
}

type Result struct {
	Input    flyclient.Tick
	Response flyclient.Response
	Keys     body.Input
	Position [3]float64
}

type Config struct {
	World     World
	Brain     Brain
	Recorder  Recorder
	Mover     *body.Mover
	Channels  *ChannelMapper
	Translate MotorTranslator
	Steps     int
}

type Loop struct {
	world     World
	sensor    *senses.Sensor
	mover     *body.Mover
	brain     Brain
	recorder  Recorder
	channels  *ChannelMapper
	translate MotorTranslator
	steps     int
}

func New(config Config) (*Loop, error) {
	if config.World == nil {
		return nil, fmt.Errorf("flybody: world is required")
	}
	if config.Brain == nil {
		return nil, fmt.Errorf("flybody: brain is required")
	}
	if config.Recorder == nil {
		return nil, fmt.Errorf("flybody: recorder is required")
	}
	if config.Mover == nil {
		return nil, fmt.Errorf("flybody: mover is required")
	}
	if config.Channels == nil {
		return nil, fmt.Errorf("flybody: channel mapper is required")
	}
	if config.Translate == nil {
		return nil, fmt.Errorf("flybody: motor translator is required")
	}
	if config.Steps <= 0 {
		return nil, fmt.Errorf("flybody: steps per tick must be positive")
	}
	return &Loop{
		world: config.World, sensor: senses.New(), mover: config.Mover,
		brain: config.Brain, recorder: config.Recorder, channels: config.Channels,
		translate: config.Translate, steps: config.Steps,
	}, nil
}

func (l *Loop) Tick(ctx context.Context, frame Frame) (Result, error) {
	result := Result{Position: l.mover.Pos}
	if frame.NewLife {
		l.sensor = senses.New()
	}
	reading := l.sensor.Tick(l.world, frame.Input)
	strengths, err := l.channels.Strengths(reading)
	if err != nil {
		return result, err
	}
	input := flyclient.Tick{
		Strengths: strengths, Steps: l.steps,
		Learn: frame.Learn, Forget: frame.Forget, NewLife: frame.NewLife,
	}
	result.Input = input
	response, err := l.brain.Tick(ctx, input)
	result.Response = response
	if err != nil {
		return result, err
	}
	keys, err := l.translate(response, frame.Input.Yaw)
	if err != nil {
		return result, err
	}
	result.Keys = keys
	l.mover.Tick(l.world, keys)
	result.Position = l.mover.Pos
	if err := l.recorder.WriteTick(input, response, tickExtras(keys, result.Position)); err != nil {
		return result, err
	}
	return result, nil
}

func tickExtras(keys body.Input, position [3]float64) map[string]any {
	return map[string]any{
		"position": []float64{position[0], position[1], position[2]},
		"keys": map[string]any{
			"forward": keys.Forward,
			"left":    keys.Left,
			"jump":    keys.Jump,
			"sprint":  keys.Sprint,
			"yaw":     keys.Yaw,
		},
	}
}
