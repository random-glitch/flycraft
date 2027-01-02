package flyview

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"testing"
	"time"
)

func testNumber(value float64) *float64 {
	return &value
}

func testState(jump bool) *State {
	return &State{
		Position: []float64{1, 2, 3}, Health: testNumber(20), Hunger: testNumber(10), Yaw: testNumber(4),
		Keys: map[string]bool{"jump": jump, "forward": true},
	}
}

func testTick(sequence uint64) Tick {
	return Tick{
		Sequence: sequence, Generation: 1, ReadoutIDs: []uint32{7001, 7002}, Counts: []uint32{3, 7}, Sensors: []float64{0, 2.5},
		Pre: testState(false), Post: testState(true),
	}
}

func testFrame(sequence uint64) GameFrame {
	return GameFrame{Sequence: sequence, Generation: 1, Image: "data:image/png;base64,AA==", Width: 1, Height: 1}
}

func testConfig() Config {
	return Config{
		Readout: []ReadoutCell{{ID: 7001, Name: "made-up escape", Kind: "escape"}, {ID: 7002, Name: "made-up walk", Kind: "walk"}},
		Groups:  [][]uint32{{}, {7003}},
	}
}

func newTestHub(t *testing.T, mutate func(*Config)) *Hub {
	t.Helper()
	config := testConfig()
	if mutate != nil {
		mutate(&config)
	}
	hub, err := New(config)
	if err != nil {
		t.Fatal(err)
	}
	return hub
}

func TestValidateTickRejectsMalformedInput(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Tick)
	}{
		{"zero sequence", func(tick *Tick) { tick.Sequence = 0 }},
		{"unsafe sequence", func(tick *Tick) { tick.Sequence = MaxSafeInteger + 1 }},
		{"zero generation", func(tick *Tick) { tick.Generation = 0 }},
		{"unsafe generation", func(tick *Tick) { tick.Generation = MaxSafeInteger + 1 }},
		{"count alignment", func(tick *Tick) { tick.Counts = tick.Counts[:1] }},
		{"empty sensors", func(tick *Tick) { tick.Sensors = nil }},
		{"nonzero group zero", func(tick *Tick) { tick.Sensors[0] = 1 }},
		{"negative sensor", func(tick *Tick) { tick.Sensors[1] = -1 }},
		{"NaN sensor", func(tick *Tick) { tick.Sensors[1] = math.NaN() }},
		{"infinite sensor", func(tick *Tick) { tick.Sensors[1] = math.Inf(1) }},
		{"missing pre", func(tick *Tick) { tick.Pre = nil }},
		{"missing post", func(tick *Tick) { tick.Post = nil }},
		{"position length", func(tick *Tick) { tick.Pre.Position = []float64{1, 2} }},
		{"nonfinite position", func(tick *Tick) { tick.Post.Position[2] = math.NaN() }},
		{"missing health", func(tick *Tick) { tick.Pre.Health = nil }},
		{"nonfinite hunger", func(tick *Tick) { tick.Post.Hunger = testNumber(math.Inf(-1)) }},
		{"missing yaw", func(tick *Tick) { tick.Pre.Yaw = nil }},
		{"missing keys", func(tick *Tick) { tick.Post.Keys = nil }},
		{"missing jump", func(tick *Tick) { delete(tick.Post.Keys, "jump") }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tick := testTick(1)
			test.mutate(&tick)
			if err := ValidateTick(tick); err == nil {
				t.Fatalf("ValidateTick accepted malformed tick: %+v", tick)
			}
		})
	}
	if err := ValidateTick(testTick(1)); err != nil {
		t.Fatalf("valid made-up tick rejected: %v", err)
	}
}

func TestReadoutAlignmentAndGroupZeroAreEnforced(t *testing.T) {
	hub := newTestHub(t, nil)
	wrongOrder := testTick(1)
	wrongOrder.ReadoutIDs[0], wrongOrder.ReadoutIDs[1] = wrongOrder.ReadoutIDs[1], wrongOrder.ReadoutIDs[0]
	if err := hub.PublishTick(wrongOrder); err == nil {
		t.Fatal("accepted reordered readout IDs")
	}
	wrongCount := testTick(1)
	wrongCount.ReadoutIDs = wrongCount.ReadoutIDs[:1]
	if err := hub.PublishTick(wrongCount); err == nil {
		t.Fatal("accepted configured readout count mismatch")
	}
	wrongID := testTick(1)
	wrongID.ReadoutIDs[1] = 7999
	if err := hub.PublishTick(wrongID); err == nil {
		t.Fatal("accepted mismatched readout ID")
	}
	if got := hub.Metrics().MalformedTicks; got != 3 {
		t.Fatalf("malformed ticks = %d, want 3", got)
	}
}

func TestGroupCatalogueIsRequiredDeepCopiedAndAligned(t *testing.T) {
	if _, err := New(Config{Readout: testConfig().Readout}); err == nil {
		t.Fatal("accepted a missing group catalogue")
	}
	if _, err := New(Config{Readout: testConfig().Readout, Groups: [][]uint32{{7003}}}); err == nil {
		t.Fatal("accepted a nonempty group 0")
	}
	config := testConfig()
	hub, err := New(config)
	if err != nil {
		t.Fatal(err)
	}
	config.Groups[1][0] = 7999
	snapshot := hub.Snapshot()
	if len(snapshot.Groups) != 2 || len(snapshot.Groups[0]) != 0 || snapshot.Groups[1][0] != 7003 {
		t.Fatalf("snapshot groups share caller state: %+v", snapshot.Groups)
	}
	snapshot.Groups[1][0] = 7998
	if got := hub.Snapshot().Groups[1][0]; got != 7003 {
		t.Fatalf("snapshot mutation changed hub groups: %d", got)
	}
	wrongStrengths := testTick(1)
	wrongStrengths.Sensors = wrongStrengths.Sensors[:1]
	if err := hub.PublishTick(wrongStrengths); err == nil {
		t.Fatal("accepted strength/group count mismatch")
	}
}

func TestEmptyCataloguesRemainArrays(t *testing.T) {
	hub, err := New(Config{Groups: [][]uint32{{}}})
	if err != nil {
		t.Fatal(err)
	}
	empty := testTick(1)
	empty.ReadoutIDs = nil
	empty.Counts = nil
	empty.Sensors = []float64{0}
	if err := hub.PublishTick(empty); err != nil {
		t.Fatal(err)
	}
	snapshot := hub.Snapshot()
	if snapshot.Readout == nil || snapshot.Groups[0] == nil || snapshot.Tick.ReadoutIDs == nil || snapshot.Tick.Counts == nil {
		t.Fatalf("empty catalogues were not independent empty arrays: %+v", snapshot)
	}
}

func TestFreshSnapshotJSONHasEmptyGenerationZero(t *testing.T) {
	hub, err := New(Config{Groups: [][]uint32{{}}})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(hub.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	if string(fields["generation"]) != "0" || string(fields["readout"]) != "[]" || string(fields["groups"]) != "[[]]" {
		t.Fatalf("fresh snapshot shape = %s", raw)
	}
	for _, name := range []string{"tick", "frame"} {
		if _, present := fields[name]; present {
			t.Fatalf("fresh snapshot contains %s: %s", name, raw)
		}
	}
}

func TestSafeIntegerSequenceBoundaryIsAccepted(t *testing.T) {
	tickHub := newTestHub(t, nil)
	if err := tickHub.PublishTick(testTick(MaxSafeInteger)); err != nil {
		t.Fatalf("rejected maximum safe tick sequence: %v", err)
	}
	frameHub := newTestHub(t, nil)
	if err := frameHub.PublishFrame(testFrame(MaxSafeInteger)); err != nil {
		t.Fatalf("rejected maximum safe frame sequence: %v", err)
	}
}

func TestSequenceBoundsAndGenerationTransitions(t *testing.T) {
	hub := newTestHub(t, nil)
	unsafeTick := testTick(MaxSafeInteger + 1)
	if err := hub.PublishTick(unsafeTick); err == nil {
		t.Fatal("accepted tick sequence above JavaScript safe integer")
	}
	unsafeFrame := testFrame(MaxSafeInteger + 1)
	if err := hub.PublishFrame(unsafeFrame); err == nil {
		t.Fatal("accepted frame sequence above JavaScript safe integer")
	}
	if err := hub.PublishTick(testTick(1)); err != nil {
		t.Fatal(err)
	}
	if err := hub.PublishFrame(testFrame(1)); err != nil {
		t.Fatal(err)
	}
	next := testTick(1)
	next.Generation = 2
	next.NewLife = true
	if err := hub.PublishTick(next); err != nil {
		t.Fatal(err)
	}
	oldFrame := testFrame(2)
	if err := hub.PublishFrame(oldFrame); err == nil {
		t.Fatal("accepted an old-generation frame after new life")
	}
	if snapshot := hub.Snapshot(); snapshot.Generation != 2 || snapshot.Frame != nil {
		t.Fatalf("snapshot retained old-life frame: %+v", snapshot)
	}
}

func TestNewLifeRequiresLaterGenerationWithPriorState(t *testing.T) {
	tests := []struct {
		name             string
		mixed            bool
		rejectedSequence uint64
	}{
		{name: "frame only", rejectedSequence: 1},
		{name: "mixed tick and frame", mixed: true, rejectedSequence: 2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			hub := newTestHub(t, nil)
			if err := hub.PublishFrame(testFrame(1)); err != nil {
				t.Fatal(err)
			}
			if test.mixed {
				if err := hub.PublishTick(testTick(1)); err != nil {
					t.Fatal(err)
				}
			}
			before := hub.Snapshot()
			rejected := testTick(test.rejectedSequence)
			rejected.Generation = 1
			rejected.NewLife = true
			if err := hub.PublishTick(rejected); err == nil {
				t.Fatal("accepted same-generation new_life with prior life state")
			}
			after := hub.Snapshot()
			if after.Generation != before.Generation || after.Frame == nil || after.Frame.Sequence != before.Frame.Sequence {
				t.Fatalf("rejected new_life changed frame state: before=%+v after=%+v", before, after)
			}
			if test.mixed {
				if after.Tick == nil || after.Tick.Sequence != before.Tick.Sequence {
					t.Fatalf("rejected new_life changed tick state: before=%+v after=%+v", before, after)
				}
			} else if after.Tick != nil {
				t.Fatalf("rejected frame-only new_life published a tick: %+v", after.Tick)
			}
			ordinary := testTick(test.rejectedSequence)
			ordinary.Generation = 1
			if err := hub.PublishTick(ordinary); err != nil {
				t.Fatalf("rejected new_life consumed sequence %d: %v", test.rejectedSequence, err)
			}
			next := testTick(1)
			next.Generation = 2
			next.NewLife = true
			if err := hub.PublishTick(next); err != nil {
				t.Fatal(err)
			}
			final := hub.Snapshot()
			if final.Generation != 2 || final.Frame != nil || final.Tick == nil || final.Tick.Generation != 2 {
				t.Fatalf("valid later new_life did not clear old frame: %+v", final)
			}
		})
	}
}

func TestSequenceGapIsReportedWithoutDroppingLaterTick(t *testing.T) {
	hub := newTestHub(t, nil)
	if err := hub.PublishTick(testTick(1)); err != nil {
		t.Fatal(err)
	}
	if err := hub.PublishTick(testTick(4)); err != nil {
		t.Fatalf("valid tick after a gap was rejected: %v", err)
	}
	metrics := hub.Metrics()
	if metrics.SequenceGaps != 2 || metrics.PublishedTicks != 2 {
		t.Fatalf("metrics after gap = %+v", metrics)
	}
	if err := hub.PublishTick(testTick(4)); err == nil {
		t.Fatal("accepted duplicate sequence")
	}
	if got := hub.Metrics().MalformedTicks; got != 1 {
		t.Fatalf("malformed ticks = %d, want 1", got)
	}
}

func TestReplayMetricsAndIndependentSnapshots(t *testing.T) {
	hub := newTestHub(t, func(config *Config) {
		config.ReplayLimit = 2
		config.ClientQueue = 4
	})
	original := testTick(1)
	if err := hub.PublishTick(original); err != nil {
		t.Fatal(err)
	}
	original.Counts[0] = 999
	original.Sensors[1] = 999
	original.Pre.Position[0] = 999
	original.Post.Keys["jump"] = false
	for sequence := uint64(2); sequence <= 3; sequence++ {
		if err := hub.PublishTick(testTick(sequence)); err != nil {
			t.Fatal(err)
		}
	}
	metrics := hub.Metrics()
	if metrics.DroppedOldestTicks != 1 {
		t.Fatalf("dropped oldest ticks = %d, want 1", metrics.DroppedOldestTicks)
	}
	snapshot := hub.Snapshot()
	if len(snapshot.ReplayTicks) != 2 || snapshot.ReplayTicks[0].Sequence != 2 || snapshot.ReplayTicks[1].Sequence != 3 {
		t.Fatalf("replay ticks = %+v", snapshot.ReplayTicks)
	}
	if snapshot.Tick == nil || snapshot.Tick.Counts[0] != 3 || snapshot.Tick.Sensors[1] != 2.5 || snapshot.Tick.Pre.Position[0] != 1 || !snapshot.Tick.Post.Keys["jump"] {
		t.Fatalf("published tick shares caller state: %+v", snapshot.Tick)
	}
	snapshot.Tick.Counts[0] = 1234
	snapshot.Tick.Post.Keys["jump"] = false
	snapshot.Readout[0].Name = "changed"
	fresh := hub.Snapshot()
	if fresh.Tick.Counts[0] != 3 || !fresh.Tick.Post.Keys["jump"] || fresh.Readout[0].Name != "made-up escape" {
		t.Fatalf("snapshot mutation changed hub state: %+v", fresh)
	}
}

func TestFrameValidationAndReplay(t *testing.T) {
	hub := newTestHub(t, func(config *Config) { config.ReplayLimit = 1 })
	if err := hub.PublishFrame(testFrame(1)); err != nil {
		t.Fatal(err)
	}
	if err := hub.PublishFrame(testFrame(2)); err != nil {
		t.Fatal(err)
	}
	if got := hub.Metrics().DroppedOldestFrames; got != 1 {
		t.Fatalf("dropped oldest frames = %d, want 1", got)
	}
	bad := testFrame(3)
	bad.Image = "data:text/html;base64,PHNjcmlwdD4="
	if err := hub.PublishFrame(bad); err == nil {
		t.Fatal("accepted non-image frame")
	}
	if got := hub.Metrics().MalformedFrames; got != 1 {
		t.Fatalf("malformed frames = %d, want 1", got)
	}
}

type channelTickSource chan TickResult

func (source channelTickSource) Ticks(context.Context) <-chan TickResult {
	return source
}

type channelFrameSource chan FrameResult

func (source channelFrameSource) Frames(context.Context) <-chan FrameResult {
	return source
}

func TestRunInjectsFakeTickAndFrameSources(t *testing.T) {
	hub := newTestHub(t, nil)
	ticks := make(channelTickSource, 1)
	frames := make(channelFrameSource, 1)
	done := make(chan struct{})
	go func() {
		hub.Run(context.Background(), ticks, frames)
		close(done)
	}()
	ticks <- TickResult{Tick: testTick(1)}
	frames <- FrameResult{Frame: testFrame(1)}
	deadline := time.Now().Add(2 * time.Second)
	for (hub.Metrics().PublishedTicks != 1 || hub.Metrics().PublishedFrames != 1) && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	snapshot := hub.Snapshot()
	if snapshot.Tick == nil || snapshot.Tick.Sequence != 1 || snapshot.Frame == nil || snapshot.Frame.Sequence != 1 {
		t.Fatalf("fake sources were not published: %+v", snapshot)
	}
	close(ticks)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not stop after fake tick source closed")
	}
}

func TestRunReportsSourceFailureAndStops(t *testing.T) {
	hub := newTestHub(t, nil)
	ticks := make(channelTickSource, 1)
	frames := make(channelFrameSource)
	done := make(chan struct{})
	go func() {
		hub.Run(context.Background(), ticks, frames)
		close(done)
	}()
	ticks <- TickResult{Err: errors.New("made-up source failure")}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not stop after source failure")
	}
	if got := hub.Metrics().SourceFailures; got != 1 {
		t.Fatalf("source failures = %d, want 1", got)
	}
	if !hub.Snapshot().Closed {
		t.Fatal("hub remained open after source failure")
	}
}

func TestRunCancellationStopsPumps(t *testing.T) {
	hub := newTestHub(t, nil)
	ticks := make(channelTickSource)
	frames := make(channelFrameSource)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		hub.Run(ctx, ticks, frames)
		close(done)
	}()
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not stop after cancellation")
	}
	if !hub.Snapshot().Closed {
		t.Fatal("hub remained open after cancellation")
	}
}

func TestListenPolicy(t *testing.T) {
	for _, address := range []string{"127.0.0.1:0", "localhost:0", "[::1]:0"} {
		if err := ValidateListenAddress(address); err != nil {
			t.Errorf("loopback %q rejected: %v", address, err)
		}
	}
	for _, address := range []string{":0", "0.0.0.0:0", "192.0.2.1:0", "[::]:0", "not an address"} {
		if err := ValidateListenAddress(address); err == nil {
			t.Errorf("non-loopback or invalid address %q accepted", address)
		}
	}
	listener, err := ListenLoopback("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
}
