package flybody

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Tnze/go-mc/level/block"
	"github.com/random-glitch/flycraft/body"
	"github.com/random-glitch/flycraft/flyclient"
	"github.com/random-glitch/flycraft/record"
	"github.com/random-glitch/flycraft/senses"
	worldpkg "github.com/random-glitch/flycraft/world"
)

var _ Brain = (*flyclient.Client)(nil)
var _ Recorder = (*record.Writer)(nil)
var _ World = (*worldpkg.World)(nil)

type testWorld struct {
	states map[[3]int]int
}

func newTestWorld(t *testing.T) *testWorld {
	t.Helper()
	stone := testBlockState(t, "stone")
	world := &testWorld{states: make(map[[3]int]int)}
	for x := -8; x <= 8; x++ {
		for z := -8; z <= 8; z++ {
			world.states[[3]int{x, -1, z}] = stone
		}
	}
	return world
}

func testBlockState(t *testing.T, name string) int {
	t.Helper()
	for index, state := range block.StateList {
		if state.ID() == "minecraft:"+name {
			return index
		}
	}
	t.Fatalf("block %s is not in go-mc", name)
	return 0
}

func (w *testWorld) State(x, y, z int) (int, bool) {
	return w.states[[3]int{x, y, z}], true
}

func (w *testWorld) At(x, y, z int) body.Block {
	if w.states[[3]int{x, y, z}] == 0 {
		return body.Block{}
	}
	return body.Block{Boxes: []body.Box{{
		Min: [3]float64{0, 0, 0}, Max: [3]float64{1, 1, 1},
	}}}
}

type fakeBrain struct {
	ticks    []flyclient.Tick
	response flyclient.Response
	err      error
}

func (b *fakeBrain) Tick(_ context.Context, input flyclient.Tick) (flyclient.Response, error) {
	input.Strengths = append([]float64(nil), input.Strengths...)
	b.ticks = append(b.ticks, input)
	response := b.response
	if response.StepsDone == 0 {
		response.StepsDone = uint32(input.Steps)
	}
	return response, b.err
}

type fakeRecorder struct {
	inputs    []flyclient.Tick
	responses []flyclient.Response
	extras    []map[string]any
	err       error
}

func (r *fakeRecorder) WriteTick(input flyclient.Tick, response flyclient.Response, extras map[string]any) error {
	input.Strengths = append([]float64(nil), input.Strengths...)
	r.inputs = append(r.inputs, input)
	r.responses = append(r.responses, response)
	r.extras = append(r.extras, extras)
	return r.err
}

func testInput(entities ...senses.Entity) senses.Input {
	return senses.Input{
		Feet: [3]float64{}, EyeHeight: 1.62, Yaw: 0, Entities: entities,
	}
}

func testAppetites(kind senses.Kind, value float64) AppetiteTable {
	var appetites AppetiteTable
	appetites[kind] = value
	return appetites
}

func testMapper(t *testing.T, appetites AppetiteTable, channels ...Channel) *ChannelMapper {
	t.Helper()
	mapper, err := NewChannelMapper(appetites, channels)
	if err != nil {
		t.Fatal(err)
	}
	return mapper
}

func testLoop(t *testing.T, world World, mover *body.Mover, mapper *ChannelMapper, brain Brain, recorder Recorder, translator MotorTranslator) *Loop {
	t.Helper()
	if mover == nil {
		mover = &body.Mover{Pos: [3]float64{0.5, 0, 0.5}, OnGround: true}
	}
	loop, err := New(Config{
		World: world, Brain: brain, Recorder: recorder, Mover: mover,
		Channels: mapper, Translate: translator, Steps: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	return loop
}

func zeroTranslator(flyclient.Response, float64) (body.Input, error) {
	return body.Input{}, nil
}

func TestChannelMapperIndependentScaling(t *testing.T) {
	var reading senses.Reading
	reading.Left[senses.Food].Sight = 0.2
	reading.Right[senses.Food].Sight = 0.1
	reading.Left[senses.Danger].Looming = 0.3
	reading.Right[senses.Danger].Looming = 0.4
	reading.Left[senses.Food].Touch = true
	reading.Right[senses.Food].Touch = false
	appetites := testAppetites(senses.Food, 2)
	appetites[senses.Danger] = 3
	mapper := testMapper(t, appetites,
		Channel{Kind: senses.Food, Side: SideLeft, Signal: SignalSight, Group: 1, Gain: 10},
		Channel{Kind: senses.Danger, Side: SideLeft, Signal: SignalLooming, Group: 1, Gain: 30},
		Channel{Kind: senses.Food, Side: SideRight, Signal: SignalSight, Group: 2, Gain: 20},
		Channel{Kind: senses.Danger, Side: SideRight, Signal: SignalLooming, Group: 3, Gain: 40},
		Channel{Kind: senses.Food, Side: SideLeft, Signal: SignalTouch, Group: 4, Gain: 50},
		Channel{Kind: senses.Food, Side: SideRight, Signal: SignalTouch, Group: 5, Gain: 60},
	)
	strengths, err := mapper.Strengths(reading)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]float64{
		1: 0.2*10*2 + 0.3*30*3,
		2: 0.1 * 20 * 2,
		3: 0.4 * 40 * 3,
		4: 50 * 2,
		5: 0,
	}
	for group, expected := range want {
		if strengths[group] != expected {
			t.Errorf("group %d strength = %v, want %v", group, strengths[group], expected)
		}
	}
	if len(strengths) != flyclient.MaxGroups || strengths[0] != 0 {
		t.Fatalf("strengths = %v", strengths)
	}
}

func TestRealSensorChannelScaling(t *testing.T) {
	world := newTestWorld(t)
	sensor := senses.New()
	input := testInput(
		senses.Entity{ID: 1, Kind: "minecraft:cow", Position: [3]float64{2, 0, 5}},
		senses.Entity{ID: 2, Kind: "minecraft:cow", Position: [3]float64{-2, 0, 5}},
		senses.Entity{ID: 3, Kind: "minecraft:creeper", Position: [3]float64{0, 0, 8}},
	)
	sensor.Tick(world, input)
	input.Entities[2].Position[2] = 7
	reading := sensor.Tick(world, input)
	if reading.Left[senses.Food].Sight == 0 || reading.Right[senses.Food].Sight == 0 ||
		reading.Left[senses.Danger].Looming+reading.Right[senses.Danger].Looming == 0 {
		t.Fatalf("real sensor fixture has no sight/looming signals: %+v", reading)
	}
	appetites := testAppetites(senses.Food, 2)
	appetites[senses.Danger] = 3
	mapper := testMapper(t, appetites,
		Channel{Kind: senses.Food, Side: SideLeft, Signal: SignalSight, Group: 1, Gain: 10},
		Channel{Kind: senses.Food, Side: SideRight, Signal: SignalSight, Group: 2, Gain: 20},
		Channel{Kind: senses.Danger, Side: SideLeft, Signal: SignalLooming, Group: 3, Gain: 30},
		Channel{Kind: senses.Danger, Side: SideRight, Signal: SignalLooming, Group: 4, Gain: 40},
	)
	strengths, err := mapper.Strengths(reading)
	if err != nil {
		t.Fatal(err)
	}
	want := []float64{
		reading.Left[senses.Food].Sight * 10 * 2,
		reading.Right[senses.Food].Sight * 20 * 2,
		reading.Left[senses.Danger].Looming * 30 * 3,
		reading.Right[senses.Danger].Looming * 40 * 3,
	}
	for group, expected := range want {
		if strengths[group+1] != expected {
			t.Errorf("group %d strength = %v, want %v", group+1, strengths[group+1], expected)
		}
	}
}

func TestRealSensorAndMoverLoop(t *testing.T) {
	world := newTestWorld(t)
	mover := &body.Mover{Pos: [3]float64{0.5, 0, 0.5}, OnGround: true}
	appetites := testAppetites(senses.Food, 2)
	mapper := testMapper(t, appetites,
		Channel{Kind: senses.Food, Side: SideLeft, Signal: SignalSight, Group: 1, Gain: 100},
		Channel{Kind: senses.Food, Side: SideRight, Signal: SignalSight, Group: 2, Gain: 200},
	)
	brain := &fakeBrain{response: flyclient.Response{OK: true, Tick: 1, Counts: []uint32{2}}}
	recorder := &fakeRecorder{}
	translatorCalls := 0
	var gotResponse flyclient.Response
	var gotYaw float64
	translator := func(response flyclient.Response, yaw float64) (body.Input, error) {
		translatorCalls++
		gotResponse, gotYaw = response, yaw
		return body.Input{Forward: 1, Left: -1, Jump: true, Sprint: true, Yaw: yaw}, nil
	}
	loop := testLoop(t, world, mover, mapper, brain, recorder, translator)
	frame := Frame{Input: testInput(
		senses.Entity{ID: 1, Kind: "minecraft:cow", Position: [3]float64{2, 0, 5}},
		senses.Entity{ID: 2, Kind: "minecraft:cow", Position: [3]float64{-2, 0, 5}},
	)}
	frame.Input.Feet = mover.Pos
	initial := *mover
	result, err := loop.Tick(context.Background(), frame)
	if err != nil {
		t.Fatal(err)
	}
	if len(brain.ticks) != 1 || len(result.Input.Strengths) != flyclient.MaxGroups {
		t.Fatalf("brain ticks = %d, input = %+v", len(brain.ticks), result.Input)
	}
	if result.Input.Strengths[1] <= 0 || result.Input.Strengths[2] <= 0 {
		t.Fatalf("real sensor did not reach both sides: %v", result.Input.Strengths)
	}
	if translatorCalls != 1 || gotYaw != frame.Input.Yaw || !reflect.DeepEqual(gotResponse, result.Response) {
		t.Fatalf("translator calls/response/yaw = %d/%+v/%v", translatorCalls, gotResponse, gotYaw)
	}
	wantKeys := body.Input{Forward: 1, Left: -1, Jump: true, Sprint: true, Yaw: frame.Input.Yaw}
	if !reflect.DeepEqual(result.Keys, wantKeys) {
		t.Fatalf("keys = %+v, want %+v", result.Keys, wantKeys)
	}
	reference := initial
	reference.Tick(world, wantKeys)
	if !reflect.DeepEqual(*mover, reference) {
		t.Fatalf("mover = %+v, want one reference tick %+v", *mover, reference)
	}
	if result.Position != mover.Pos || len(recorder.inputs) != 1 || len(recorder.extras) != 1 {
		t.Fatalf("result/record = %+v/%+v", result, recorder.inputs)
	}
	if !reflect.DeepEqual(recorder.inputs[0], result.Input) || !reflect.DeepEqual(recorder.responses[0], result.Response) {
		t.Fatalf("recorded brain values differ: %+v %+v", recorder.inputs[0], recorder.responses[0])
	}
	position, ok := recorder.extras[0]["position"].([]float64)
	if !ok || !reflect.DeepEqual(position, []float64{result.Position[0], result.Position[1], result.Position[2]}) {
		t.Fatalf("position extra = %#v", recorder.extras[0]["position"])
	}
	if _, ok := recorder.extras[0]["keys"].(map[string]any); !ok {
		t.Fatalf("keys extra = %#v", recorder.extras[0]["keys"])
	}
}

func TestSmellAndDisplayRowsAreNotInputs(t *testing.T) {
	world := newTestWorld(t)
	reading := senses.New().Tick(world, testInput(
		senses.Entity{ID: 1, Kind: "minecraft:cow", Position: [3]float64{0, 0, -5}},
	))
	if len(reading.Things) == 0 || reading.Left[senses.Food].Smell <= 0 {
		t.Fatalf("test reading has no display/smell fixture: %+v", reading)
	}
	appetites := testAppetites(senses.Food, 1)
	mapper := testMapper(t, appetites,
		Channel{Kind: senses.Food, Side: SideLeft, Signal: SignalSight, Group: 1, Gain: 10},
		Channel{Kind: senses.Food, Side: SideRight, Signal: SignalSight, Group: 2, Gain: 10},
		Channel{Kind: senses.Food, Side: SideLeft, Signal: SignalLooming, Group: 3, Gain: 10},
		Channel{Kind: senses.Food, Side: SideRight, Signal: SignalLooming, Group: 4, Gain: 10},
		Channel{Kind: senses.Food, Side: SideLeft, Signal: SignalTouch, Group: 5, Gain: 10},
		Channel{Kind: senses.Food, Side: SideRight, Signal: SignalTouch, Group: 6, Gain: 10},
	)
	base, err := mapper.Strengths(reading)
	if err != nil {
		t.Fatal(err)
	}
	displayOnly := reading
	displayOnly.Things = []senses.Thing{{Kind: senses.Food, Distance: 999, Angle: math.NaN()}}
	displayStrengths, err := mapper.Strengths(displayOnly)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(base, displayStrengths) {
		t.Fatalf("display rows changed strengths: %v versus %v", base, displayStrengths)
	}
	smellOnly := reading
	smellOnly.Left[senses.Food].Smell = math.NaN()
	smellOnly.Right[senses.Food].Smell = math.Inf(1)
	smellStrengths, err := mapper.Strengths(smellOnly)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(base, smellStrengths) {
		t.Fatalf("smell changed strengths: %v versus %v", base, smellStrengths)
	}
}

func TestGroupZeroRefusalAndZeroStrength(t *testing.T) {
	_, err := NewChannelMapper(AppetiteTable{}, []Channel{{
		Kind: senses.Food, Side: SideLeft, Signal: SignalSight, Group: 0, Gain: 1,
	}})
	if err == nil || !strings.Contains(err.Error(), "group 0") {
		t.Fatalf("group-0 channel error = %v", err)
	}
	mapper := testMapper(t, testAppetites(senses.Food, 1),
		Channel{Kind: senses.Food, Side: SideLeft, Signal: SignalSight, Group: 1, Gain: 10},
	)
	var reading senses.Reading
	reading.Left[senses.Food].Sight = 1
	strengths, err := mapper.Strengths(reading)
	if err != nil {
		t.Fatal(err)
	}
	if strengths[0] != 0 || len(strengths) != flyclient.MaxGroups {
		t.Fatalf("group-0 strength = %v", strengths)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	accepted := make(chan struct{}, 1)
	go func() {
		connection, acceptErr := listener.Accept()
		if acceptErr == nil {
			accepted <- struct{}{}
			_ = connection.Close()
		}
	}()
	_, err = Connect(context.Background(), listener.Addr().String(), flyclient.Config{
		Groups: [][]uint32{{7}, {8}}, Timeout: 50 * time.Millisecond,
	})
	if err == nil || !strings.Contains(err.Error(), "group 0") {
		t.Fatalf("group-0 connect error = %v", err)
	}
	select {
	case <-accepted:
		t.Fatal("connect dialed before refusing group 0")
	case <-time.After(50 * time.Millisecond):
	}
	_ = listener.Close()
}

func TestInvalidValuesAreErrors(t *testing.T) {
	valid := Channel{Kind: senses.Food, Side: SideLeft, Signal: SignalSight, Group: 1, Gain: 1}
	channels := []struct {
		name    string
		channel Channel
	}{
		{"negative group", Channel{Kind: senses.Food, Side: SideLeft, Signal: SignalSight, Group: -1, Gain: 1}},
		{"large group", Channel{Kind: senses.Food, Side: SideLeft, Signal: SignalSight, Group: flyclient.MaxGroups, Gain: 1}},
		{"negative gain", Channel{Kind: senses.Food, Side: SideLeft, Signal: SignalSight, Group: 1, Gain: -1}},
		{"NaN gain", Channel{Kind: senses.Food, Side: SideLeft, Signal: SignalSight, Group: 1, Gain: math.NaN()}},
		{"infinite gain", Channel{Kind: senses.Food, Side: SideLeft, Signal: SignalSight, Group: 1, Gain: math.Inf(1)}},
		{"invalid kind", Channel{Kind: senses.KindCount, Side: SideLeft, Signal: SignalSight, Group: 1, Gain: 1}},
		{"invalid side", Channel{Kind: senses.Food, Side: Side(99), Signal: SignalSight, Group: 1, Gain: 1}},
		{"invalid signal", Channel{Kind: senses.Food, Side: SideLeft, Signal: Signal(99), Group: 1, Gain: 1}},
	}
	for _, test := range channels {
		t.Run(test.name, func(t *testing.T) {
			if _, err := NewChannelMapper(AppetiteTable{}, []Channel{test.channel}); err == nil {
				t.Fatal("invalid channel was accepted")
			}
		})
	}
	for _, value := range []float64{-1, math.NaN(), math.Inf(1)} {
		if _, err := NewChannelMapper(testAppetites(senses.Food, value), []Channel{valid}); err == nil {
			t.Errorf("appetite %v was accepted", value)
		}
	}
	for _, test := range []struct {
		name  string
		value float64
	}{
		{"NaN signal", math.NaN()},
		{"infinite signal", math.Inf(1)},
		{"negative signal", -1},
	} {
		t.Run(test.name, func(t *testing.T) {
			mapper := testMapper(t, testAppetites(senses.Food, 1), Channel{Kind: senses.Food, Side: SideLeft, Signal: SignalSight, Group: 31, Gain: 1})
			var reading senses.Reading
			reading.Left[senses.Food].Sight = test.value
			if _, err := mapper.Strengths(reading); err == nil {
				t.Fatal("invalid signal was accepted")
			}
		})
	}
	maximum := float64(flyclient.MaxInputUnits) * flyclient.StepsPerSecond / (1 << 24)
	mapper := testMapper(t, testAppetites(senses.Food, 1), Channel{Kind: senses.Food, Side: SideLeft, Signal: SignalSight, Group: 31, Gain: maximum + 1})
	var reading senses.Reading
	reading.Left[senses.Food].Sight = 1
	if _, err := mapper.Strengths(reading); err == nil {
		t.Fatal("out-of-range strength was accepted")
	}
}

func TestNewLifeClearsHistoryAndFlagsPassThrough(t *testing.T) {
	world := newTestWorld(t)
	appetites := testAppetites(senses.Danger, 1)
	mapper := testMapper(t, appetites,
		Channel{Kind: senses.Danger, Side: SideLeft, Signal: SignalLooming, Group: 1, Gain: 1000},
		Channel{Kind: senses.Danger, Side: SideRight, Signal: SignalLooming, Group: 2, Gain: 1000},
	)
	brain := &fakeBrain{response: flyclient.Response{OK: true}}
	recorder := &fakeRecorder{}
	loop := testLoop(t, world, nil, mapper, brain, recorder, zeroTranslator)
	entity := senses.Entity{ID: 1, Kind: "minecraft:creeper", Position: [3]float64{0, 0, 8}}
	frames := []Frame{
		{Input: testInput(entity), NewLife: true},
		{Input: testInput(entity), Learn: true, Forget: true},
		{Input: testInput(entity), NewLife: true},
	}
	frames[1].Input.Entities[0].Position[2] = 7
	frames[2].Input.Entities[0].Position[2] = 7
	results := make([]Result, len(frames))
	for index, frame := range frames {
		result, err := loop.Tick(context.Background(), frame)
		if err != nil {
			t.Fatal(err)
		}
		results[index] = result
	}
	if results[0].Input.Strengths[1] != 0 || results[0].Input.Strengths[2] != 0 {
		t.Fatalf("first life has looming input: %v", results[0].Input.Strengths)
	}
	if results[1].Input.Strengths[1]+results[1].Input.Strengths[2] <= 0 {
		t.Fatalf("approach did not produce looming input: %v", results[1].Input.Strengths)
	}
	if results[2].Input.Strengths[1] != 0 || results[2].Input.Strengths[2] != 0 {
		t.Fatalf("new life retained sensor history: %v", results[2].Input.Strengths)
	}
	if len(brain.ticks) != 3 {
		t.Fatalf("brain calls = %d", len(brain.ticks))
	}
	for index, frame := range frames {
		got := brain.ticks[index]
		if got.Learn != frame.Learn || got.Forget != frame.Forget || got.NewLife != frame.NewLife {
			t.Errorf("tick %d flags = %+v, want %+v", index, got, frame)
		}
	}
}

func TestBrainErrorsStopWithoutSideEffects(t *testing.T) {
	for _, test := range []struct {
		name string
		err  error
	}{
		{"ordinary", errors.New("brain failed")},
		{"uncertain", fmt.Errorf("tick failed: %w", flyclient.ErrMayHaveRun)},
	} {
		t.Run(test.name, func(t *testing.T) {
			world := newTestWorld(t)
			mover := &body.Mover{Pos: [3]float64{0.5, 0, 0.5}, OnGround: true}
			initial := *mover
			brain := &fakeBrain{err: test.err}
			recorder := &fakeRecorder{}
			translatorCalls := 0
			loop := testLoop(t, world, mover, testMapper(t, AppetiteTable{}), brain, recorder,
				func(flyclient.Response, float64) (body.Input, error) {
					translatorCalls++
					return body.Input{Forward: 1}, nil
				})
			_, err := loop.Tick(context.Background(), Frame{Input: testInput()})
			if !errors.Is(err, test.err) {
				t.Fatalf("error = %v, want %v", err, test.err)
			}
			if len(brain.ticks) != 1 || translatorCalls != 0 || len(recorder.inputs) != 0 {
				t.Fatalf("side effects: brain=%d translator=%d recorder=%d", len(brain.ticks), translatorCalls, len(recorder.inputs))
			}
			if !reflect.DeepEqual(*mover, initial) {
				t.Fatalf("mover changed after brain error: %+v", *mover)
			}
		})
	}
}

func TestRecorderErrorReturnsAfterOneMove(t *testing.T) {
	world := newTestWorld(t)
	mover := &body.Mover{Pos: [3]float64{0.5, 0, 0.5}, OnGround: true}
	brain := &fakeBrain{response: flyclient.Response{OK: true}}
	writeErr := errors.New("write failed")
	recorder := &fakeRecorder{err: writeErr}
	keys := body.Input{Forward: 1, Left: -1, Jump: true, Sprint: true, Yaw: 0}
	translatorCalls := 0
	loop := testLoop(t, world, mover, testMapper(t, AppetiteTable{}), brain, recorder,
		func(flyclient.Response, float64) (body.Input, error) {
			translatorCalls++
			return keys, nil
		})
	_, err := loop.Tick(context.Background(), Frame{Input: testInput()})
	if !errors.Is(err, writeErr) {
		t.Fatalf("error = %v, want %v", err, writeErr)
	}
	if len(brain.ticks) != 1 || translatorCalls != 1 || len(recorder.inputs) != 1 {
		t.Fatalf("calls: brain=%d translator=%d recorder=%d", len(brain.ticks), translatorCalls, len(recorder.inputs))
	}
	reference := body.Mover{Pos: [3]float64{0.5, 0, 0.5}, OnGround: true}
	reference.Tick(world, keys)
	if !reflect.DeepEqual(*mover, reference) {
		t.Fatalf("mover = %+v, want one move %+v", *mover, reference)
	}
}

func TestTranslatorErrorStopsBeforeMove(t *testing.T) {
	world := newTestWorld(t)
	mover := &body.Mover{Pos: [3]float64{0.5, 0, 0.5}, OnGround: true}
	initial := *mover
	brain := &fakeBrain{response: flyclient.Response{OK: true}}
	recorder := &fakeRecorder{}
	translateErr := errors.New("translate failed")
	loop := testLoop(t, world, mover, testMapper(t, AppetiteTable{}), brain, recorder,
		func(flyclient.Response, float64) (body.Input, error) {
			return body.Input{}, translateErr
		})
	_, err := loop.Tick(context.Background(), Frame{Input: testInput()})
	if !errors.Is(err, translateErr) {
		t.Fatalf("error = %v, want %v", err, translateErr)
	}
	if len(brain.ticks) != 1 || len(recorder.inputs) != 0 || !reflect.DeepEqual(*mover, initial) {
		t.Fatalf("translation failure had side effects")
	}
}
