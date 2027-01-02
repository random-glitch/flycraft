package flyview

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
)

const (
	DefaultReplayLimit  = 256
	DefaultClientQueue  = 16
	DefaultHeartbeat    = 15 * time.Second
	DefaultWriteTimeout = 5 * time.Second
	MaxSafeInteger      = uint64(9007199254740991)
	maxFrameBytes       = 8 << 20
)

var ErrClosed = errors.New("flyview: stream closed")

type ReadoutCell struct {
	ID   uint32 `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
	Side string `json:"side,omitempty"`
}

type State struct {
	Position []float64       `json:"position"`
	Health   *float64        `json:"health"`
	Hunger   *float64        `json:"hunger"`
	Yaw      *float64        `json:"yaw"`
	Keys     map[string]bool `json:"keys,omitempty"`
}

type Tick struct {
	Sequence   uint64    `json:"sequence"`
	Generation uint64    `json:"generation"`
	ReadoutIDs []uint32  `json:"readout_ids"`
	Counts     []uint32  `json:"counts"`
	Sensors    []float64 `json:"sensors"`
	Pre        *State    `json:"pre"`
	Post       *State    `json:"post"`
	NewLife    bool      `json:"new_life,omitempty"`
}

type GameFrame struct {
	Sequence   uint64 `json:"sequence"`
	Generation uint64 `json:"generation"`
	Image      string `json:"image"`
	Width      int    `json:"width,omitempty"`
	Height     int    `json:"height,omitempty"`
}

type TickResult struct {
	Tick Tick
	Err  error
}

type FrameResult struct {
	Frame GameFrame
	Err   error
}

type TickSource interface {
	Ticks(context.Context) <-chan TickResult
}

type GameFrameSource interface {
	Frames(context.Context) <-chan FrameResult
}

type TickSourceFunc func(context.Context) <-chan TickResult

func (f TickSourceFunc) Ticks(ctx context.Context) <-chan TickResult {
	return f(ctx)
}

type GameFrameSourceFunc func(context.Context) <-chan FrameResult

func (f GameFrameSourceFunc) Frames(ctx context.Context) <-chan FrameResult {
	return f(ctx)
}

type Config struct {
	Readout       []ReadoutCell
	Groups        [][]uint32
	ReplayLimit   int
	ClientQueue   int
	Heartbeat     time.Duration
	WriteTimeout  time.Duration
	MaxFrameBytes int
}

type Metrics struct {
	PublishedTicks      uint64 `json:"published_ticks"`
	PublishedFrames     uint64 `json:"published_frames"`
	PublishedGrowth     uint64 `json:"published_growth"`
	DroppedOldestTicks  uint64 `json:"dropped_oldest_ticks"`
	DroppedOldestFrames uint64 `json:"dropped_oldest_frames"`
	DroppedOldestGrowth uint64 `json:"dropped_oldest_growth"`
	MalformedTicks      uint64 `json:"malformed_ticks"`
	MalformedFrames     uint64 `json:"malformed_frames"`
	MalformedGrowth     uint64 `json:"malformed_growth"`
	SequenceGaps        uint64 `json:"sequence_gaps"`
	SlowConsumers       uint64 `json:"slow_consumers"`
	SourceFailures      uint64 `json:"source_failures"`
	ActiveClients       int    `json:"active_clients"`
}

type Snapshot struct {
	Readout          []ReadoutCell      `json:"readout"`
	Groups           [][]uint32         `json:"groups"`
	Generation       uint64             `json:"generation"`
	GrowthGeneration uint64             `json:"growth_generation"`
	Tick             *Tick              `json:"tick,omitempty"`
	Frame            *GameFrame         `json:"frame,omitempty"`
	Growth           *GrowthAuditEvent  `json:"growth,omitempty"`
	ReplayTicks      []Tick             `json:"replay_ticks"`
	ReplayFrames     []GameFrame        `json:"replay_frames"`
	ReplayGrowth     []GrowthAuditEvent `json:"replay_growth"`
	Metrics          Metrics            `json:"metrics"`
	Closed           bool               `json:"closed"`
}

type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	return "flyview: " + e.Field + ": " + e.Reason
}

type streamKind int

const (
	tickStream streamKind = iota
	frameStream
	growthStream
)

type streamEvent struct {
	wire   []byte
	tick   *Tick
	frame  *GameFrame
	growth *GrowthAuditEvent
}

type subscriber struct {
	id     uint64
	kind   streamKind
	events chan []byte
	done   chan struct{}
	once   sync.Once
}

type Hub struct {
	config Config
	page   []byte

	mu               sync.Mutex
	subscribers      map[uint64]*subscriber
	nextClient       uint64
	tickEvents       []streamEvent
	frameEvents      []streamEvent
	growthEvents     []streamEvent
	latestTick       *Tick
	latestFrame      *GameFrame
	latestGrowth     *GrowthAuditEvent
	lastTick         uint64
	lastFrame        uint64
	lastGrowth       uint64
	generation       uint64
	growthGeneration uint64
	haveTick         bool
	haveFrame        bool
	haveGrowth       bool
	metrics          Metrics
	closed           bool
	done             chan struct{}
	closeOnce        sync.Once
}

func New(config Config) (*Hub, error) {
	if config.ReplayLimit < 0 || config.ClientQueue < 0 || config.Heartbeat < 0 || config.WriteTimeout < 0 || config.MaxFrameBytes < 0 {
		return nil, fmt.Errorf("flyview: negative stream limit or duration")
	}
	if config.ReplayLimit == 0 {
		config.ReplayLimit = DefaultReplayLimit
	}
	if config.ClientQueue == 0 {
		config.ClientQueue = DefaultClientQueue
	}
	if config.Heartbeat == 0 {
		config.Heartbeat = DefaultHeartbeat
	}
	if config.WriteTimeout == 0 {
		config.WriteTimeout = DefaultWriteTimeout
	}
	if config.MaxFrameBytes == 0 {
		config.MaxFrameBytes = maxFrameBytes
	}
	config.Readout = cloneReadout(config.Readout)
	config.Groups = cloneGroups(config.Groups)
	for index := range config.Readout {
		if config.Readout[index].Kind == "" {
			config.Readout[index].Kind = "other"
		}
	}
	if err := validateReadout(config.Readout); err != nil {
		return nil, err
	}
	if err := validateGroups(config.Groups); err != nil {
		return nil, err
	}
	page, err := renderPage()
	if err != nil {
		return nil, err
	}
	return &Hub{
		config: config, page: page, subscribers: make(map[uint64]*subscriber), done: make(chan struct{}),
	}, nil
}

func validateReadout(readout []ReadoutCell) error {
	seen := make(map[uint32]bool, len(readout))
	kinds := map[string]bool{"escape": true, "turn": true, "walk": true, "feed": true, "memory": true, "other": true}
	for index, cell := range readout {
		if seen[cell.ID] {
			return fmt.Errorf("flyview: readout %d duplicates cell ID %d", index, cell.ID)
		}
		seen[cell.ID] = true
		if !kinds[cell.Kind] {
			return fmt.Errorf("flyview: readout %d has invalid kind %q", index, cell.Kind)
		}
		if cell.Side != "" && cell.Side != "left" && cell.Side != "right" {
			return fmt.Errorf("flyview: readout %d has invalid side %q", index, cell.Side)
		}
	}
	return nil
}

func cloneReadout(input []ReadoutCell) []ReadoutCell {
	return append([]ReadoutCell{}, input...)
}

func validateGroups(groups [][]uint32) error {
	if len(groups) == 0 {
		return fmt.Errorf("flyview: groups: a group catalogue with group 0 is required")
	}
	if len(groups[0]) != 0 {
		return fmt.Errorf("flyview: groups[0]: input group 0 must be empty")
	}
	return nil
}

func cloneGroups(input [][]uint32) [][]uint32 {
	if input == nil {
		return nil
	}
	output := make([][]uint32, len(input))
	for index, group := range input {
		output[index] = append([]uint32{}, group...)
	}
	return output
}

func cloneState(input *State) *State {
	if input == nil {
		return nil
	}
	output := &State{Position: append([]float64(nil), input.Position...)}
	if input.Health != nil {
		value := *input.Health
		output.Health = &value
	}
	if input.Hunger != nil {
		value := *input.Hunger
		output.Hunger = &value
	}
	if input.Yaw != nil {
		value := *input.Yaw
		output.Yaw = &value
	}
	if input.Keys != nil {
		output.Keys = make(map[string]bool, len(input.Keys))
		for key, value := range input.Keys {
			output.Keys[key] = value
		}
	}
	return output
}

func cloneTick(input Tick) Tick {
	output := input
	output.ReadoutIDs = append([]uint32{}, input.ReadoutIDs...)
	output.Counts = append([]uint32{}, input.Counts...)
	output.Sensors = append([]float64{}, input.Sensors...)
	output.Pre = cloneState(input.Pre)
	output.Post = cloneState(input.Post)
	return output
}

func cloneFrame(input GameFrame) GameFrame {
	return input
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func validateState(state *State, field string, requireJump bool) error {
	if state == nil {
		return &ValidationError{Field: field, Reason: "state is required"}
	}
	if len(state.Position) != 3 {
		return &ValidationError{Field: field + ".position", Reason: "exactly three coordinates are required"}
	}
	for index, value := range state.Position {
		if !finite(value) {
			return &ValidationError{Field: fmt.Sprintf("%s.position[%d]", field, index), Reason: "coordinate must be finite"}
		}
	}
	for name, value := range map[string]*float64{"health": state.Health, "hunger": state.Hunger, "yaw": state.Yaw} {
		if value == nil {
			return &ValidationError{Field: field + "." + name, Reason: "value is required"}
		}
		if !finite(*value) {
			return &ValidationError{Field: field + "." + name, Reason: "value must be finite"}
		}
	}
	if requireJump {
		if state.Keys == nil {
			return &ValidationError{Field: field + ".keys", Reason: "post-tick keys are required"}
		}
		if _, ok := state.Keys["jump"]; !ok {
			return &ValidationError{Field: field + ".keys.jump", Reason: "explicit jump state is required"}
		}
	}
	return nil
}

func validateSequence(sequence uint64) error {
	if sequence == 0 {
		return &ValidationError{Field: "sequence", Reason: "must be positive"}
	}
	if sequence > MaxSafeInteger {
		return &ValidationError{Field: "sequence", Reason: "must not exceed JavaScript's maximum safe integer"}
	}
	return nil
}

func validateGeneration(generation uint64) error {
	if generation == 0 {
		return &ValidationError{Field: "generation", Reason: "must be positive"}
	}
	if generation > MaxSafeInteger {
		return &ValidationError{Field: "generation", Reason: "must not exceed JavaScript's maximum safe integer"}
	}
	return nil
}

func ValidateTick(tick Tick) error {
	if err := validateSequence(tick.Sequence); err != nil {
		return err
	}
	if err := validateGeneration(tick.Generation); err != nil {
		return err
	}
	if len(tick.ReadoutIDs) != len(tick.Counts) {
		return &ValidationError{Field: "counts", Reason: fmt.Sprintf("got %d counts for %d readout IDs", len(tick.Counts), len(tick.ReadoutIDs))}
	}
	if len(tick.Sensors) == 0 {
		return &ValidationError{Field: "sensors", Reason: "input group 0 must be present and zero"}
	}
	for index, value := range tick.Sensors {
		if !finite(value) {
			return &ValidationError{Field: fmt.Sprintf("sensors[%d]", index), Reason: "sensor value must be finite"}
		}
		if value < 0 {
			return &ValidationError{Field: fmt.Sprintf("sensors[%d]", index), Reason: "sensor value must not be negative"}
		}
	}
	if tick.Sensors[0] != 0 {
		return &ValidationError{Field: "sensors[0]", Reason: "input group 0 must remain empty/zero"}
	}
	if err := validateState(tick.Pre, "pre", false); err != nil {
		return err
	}
	return validateState(tick.Post, "post", true)
}

func validImage(image string, maximum int) bool {
	prefixes := []string{"data:image/png;base64,", "data:image/jpeg;base64,", "data:image/webp;base64,"}
	for _, prefix := range prefixes {
		if !strings.HasPrefix(image, prefix) {
			continue
		}
		encoded := strings.TrimPrefix(image, prefix)
		if encoded == "" || len(encoded) > maximum*2 {
			return false
		}
		decoded, err := base64.StdEncoding.DecodeString(encoded)
		return err == nil && len(decoded) <= maximum
	}
	return false
}

func ValidateFrame(frame GameFrame) error {
	if err := validateSequence(frame.Sequence); err != nil {
		return err
	}
	if err := validateGeneration(frame.Generation); err != nil {
		return err
	}
	if frame.Width < 0 || frame.Height < 0 || (frame.Width == 0) != (frame.Height == 0) {
		return &ValidationError{Field: "dimensions", Reason: "width and height must both be positive or both be omitted"}
	}
	if !validImage(frame.Image, maxFrameBytes) {
		return &ValidationError{Field: "image", Reason: "image must be a bounded base64 PNG, JPEG, or WebP data URL"}
	}
	return nil
}

func (h *Hub) validateTick(tick Tick) error {
	if err := ValidateTick(tick); err != nil {
		return err
	}
	if len(tick.ReadoutIDs) != len(h.config.Readout) {
		return &ValidationError{Field: "readout_ids", Reason: "readout count does not match configured cells"}
	}
	for index, cell := range h.config.Readout {
		if tick.ReadoutIDs[index] != cell.ID {
			return &ValidationError{Field: fmt.Sprintf("readout_ids[%d]", index), Reason: "readout ID order does not match configured cells"}
		}
	}
	if len(tick.Sensors) != len(h.config.Groups) {
		return &ValidationError{Field: "sensors", Reason: fmt.Sprintf("got %d strengths for %d input groups", len(tick.Sensors), len(h.config.Groups))}
	}
	return nil
}

func (h *Hub) validateFrame(frame GameFrame) error {
	if err := validateSequence(frame.Sequence); err != nil {
		return err
	}
	if err := validateGeneration(frame.Generation); err != nil {
		return err
	}
	if frame.Width < 0 || frame.Height < 0 || (frame.Width == 0) != (frame.Height == 0) {
		return &ValidationError{Field: "dimensions", Reason: "width and height must both be positive or both be omitted"}
	}
	if !validImage(frame.Image, h.config.MaxFrameBytes) {
		return &ValidationError{Field: "image", Reason: "image must be a bounded base64 PNG, JPEG, or WebP data URL"}
	}
	return nil
}

type errorEvent struct {
	Stream   string `json:"stream"`
	Sequence uint64 `json:"sequence,omitempty"`
	Error    string `json:"error"`
}

type gapEvent struct {
	Stream   string `json:"stream"`
	Previous uint64 `json:"previous"`
	Sequence uint64 `json:"sequence"`
	Missing  uint64 `json:"missing"`
}

type closeEvent struct {
	Reason string `json:"reason"`
}

func sseWire(name string, payload any) ([]byte, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	wire := []byte("event: " + name + "\n")
	wire = append(wire, "data: "...)
	wire = append(wire, data...)
	wire = append(wire, '\n', '\n')
	return wire, nil
}

func (h *Hub) enqueueLocked(sub *subscriber, wire []byte) {
	select {
	case <-sub.done:
		return
	default:
	}
	select {
	case sub.events <- append([]byte(nil), wire...):
	default:
		h.metrics.SlowConsumers++
		sub.once.Do(func() { close(sub.done) })
		delete(h.subscribers, sub.id)
	}
}

func (h *Hub) appendEventLocked(kind streamKind, event streamEvent) {
	events := &h.tickEvents
	switch kind {
	case frameStream:
		events = &h.frameEvents
	case growthStream:
		events = &h.growthEvents
	}
	if len(*events) >= h.config.ReplayLimit {
		copy(*events, (*events)[1:])
		(*events)[len(*events)-1] = event
		switch kind {
		case tickStream:
			h.metrics.DroppedOldestTicks++
		case frameStream:
			h.metrics.DroppedOldestFrames++
		case growthStream:
			h.metrics.DroppedOldestGrowth++
		}
		return
	}
	*events = append(*events, event)
}

func (h *Hub) broadcastLocked(kind streamKind, wire []byte) {
	for _, sub := range h.subscribers {
		if sub.kind == kind {
			h.enqueueLocked(sub, wire)
		}
	}
}

func (h *Hub) emitLocked(kind streamKind, name string, payload any, tick *Tick, frame *GameFrame) {
	wire, err := sseWire(name, payload)
	if err != nil {
		return
	}
	event := streamEvent{wire: wire, tick: tick, frame: frame}
	h.appendEventLocked(kind, event)
	h.broadcastLocked(kind, wire)
}

func (h *Hub) emitGrowthLocked(name string, payload any, event *GrowthAuditEvent, replay bool) {
	wire, err := sseWire(name, payload)
	if err != nil {
		return
	}
	if replay {
		h.appendEventLocked(growthStream, streamEvent{wire: wire, growth: event})
	}
	h.broadcastLocked(growthStream, wire)
}

func (h *Hub) reportMalformedLocked(kind streamKind, sequence uint64, err error) {
	stream := "tick"
	switch kind {
	case tickStream:
		h.metrics.MalformedTicks++
	case frameStream:
		h.metrics.MalformedFrames++
		stream = "frame"
	case growthStream:
		h.metrics.MalformedGrowth++
		stream = "growth"
		h.emitGrowthLocked("error", errorEvent{Stream: stream, Sequence: sequence, Error: err.Error()}, nil, false)
		return
	}
	h.emitLocked(kind, "error", errorEvent{Stream: stream, Sequence: sequence, Error: err.Error()}, nil, nil)
}

func (h *Hub) PublishTick(input Tick) error {
	tick := cloneTick(input)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return ErrClosed
	}
	if err := h.validateTick(tick); err != nil {
		h.reportMalformedLocked(tickStream, tick.Sequence, err)
		return err
	}
	if h.haveTick || h.haveFrame || h.generation != 0 {
		if tick.Generation < h.generation {
			err := &ValidationError{Field: "generation", Reason: fmt.Sprintf("got %d after generation %d", tick.Generation, h.generation)}
			h.reportMalformedLocked(tickStream, tick.Sequence, err)
			return err
		}
		if tick.Generation > h.generation {
			if !tick.NewLife {
				err := &ValidationError{Field: "generation", Reason: "a later generation requires an explicit new_life tick"}
				h.reportMalformedLocked(tickStream, tick.Sequence, err)
				return err
			}
			h.latestFrame = nil
			h.haveFrame = false
			h.lastFrame = 0
			h.haveTick = false
			h.lastTick = 0
		} else if tick.NewLife {
			err := &ValidationError{Field: "new_life", Reason: "new_life must mark a later generation"}
			h.reportMalformedLocked(tickStream, tick.Sequence, err)
			return err
		}
	}
	if h.haveTick {
		if h.lastTick == math.MaxUint64 || tick.Sequence <= h.lastTick {
			err := &ValidationError{Field: "sequence", Reason: fmt.Sprintf("got %d after %d; expected a later sequence", tick.Sequence, h.lastTick)}
			h.reportMalformedLocked(tickStream, tick.Sequence, err)
			return err
		}
		expected := h.lastTick + 1
		if tick.Sequence > expected {
			missing := tick.Sequence - expected
			h.metrics.SequenceGaps += missing
			h.emitLocked(tickStream, "gap", gapEvent{Stream: "tick", Previous: h.lastTick, Sequence: tick.Sequence, Missing: missing}, nil, nil)
		}
	}
	latest := cloneTick(tick)
	h.latestTick = &latest
	h.lastTick = tick.Sequence
	h.generation = tick.Generation
	h.haveTick = true
	h.metrics.PublishedTicks++
	h.emitLocked(tickStream, "tick", tick, &tick, nil)
	return nil
}

func (h *Hub) PublishFrame(input GameFrame) error {
	frame := cloneFrame(input)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return ErrClosed
	}
	if err := h.validateFrame(frame); err != nil {
		h.reportMalformedLocked(frameStream, frame.Sequence, err)
		return err
	}
	if h.haveTick {
		if frame.Generation != h.generation {
			err := &ValidationError{Field: "generation", Reason: fmt.Sprintf("frame generation %d does not match tick generation %d", frame.Generation, h.generation)}
			h.reportMalformedLocked(frameStream, frame.Sequence, err)
			return err
		}
	} else if h.haveFrame {
		if frame.Generation < h.generation {
			err := &ValidationError{Field: "generation", Reason: fmt.Sprintf("got %d after generation %d", frame.Generation, h.generation)}
			h.reportMalformedLocked(frameStream, frame.Sequence, err)
			return err
		}
		if frame.Generation > h.generation {
			h.haveFrame = false
			h.lastFrame = 0
		}
	} else if h.generation != 0 && frame.Generation < h.generation {
		err := &ValidationError{Field: "generation", Reason: fmt.Sprintf("got %d after generation %d", frame.Generation, h.generation)}
		h.reportMalformedLocked(frameStream, frame.Sequence, err)
		return err
	}
	if h.haveFrame {
		if h.lastFrame == math.MaxUint64 || frame.Sequence <= h.lastFrame {
			err := &ValidationError{Field: "sequence", Reason: fmt.Sprintf("got %d after %d; expected a later sequence", frame.Sequence, h.lastFrame)}
			h.reportMalformedLocked(frameStream, frame.Sequence, err)
			return err
		}
		expected := h.lastFrame + 1
		if frame.Sequence > expected {
			missing := frame.Sequence - expected
			h.metrics.SequenceGaps += missing
			h.emitLocked(frameStream, "gap", gapEvent{Stream: "frame", Previous: h.lastFrame, Sequence: frame.Sequence, Missing: missing}, nil, nil)
		}
	}
	h.latestFrame = &frame
	h.lastFrame = frame.Sequence
	h.generation = frame.Generation
	h.haveFrame = true
	h.metrics.PublishedFrames++
	h.emitLocked(frameStream, "frame", frame, nil, &frame)
	return nil
}

func (h *Hub) reportSourceFailure(stream string, sourceErr error) {
	if sourceErr == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.metrics.SourceFailures++
	if h.closed {
		return
	}
	kind := tickStream
	if stream == "frame" {
		kind = frameStream
	} else if stream == "growth" {
		kind = growthStream
	}
	if kind == growthStream {
		h.emitGrowthLocked("error", errorEvent{Stream: stream, Error: sourceErr.Error()}, nil, false)
		return
	}
	h.emitLocked(kind, "error", errorEvent{Stream: stream, Error: sourceErr.Error()}, nil, nil)
}

func (h *Hub) Close(reason error) {
	h.closeOnce.Do(func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		h.closed = true
		reasonText := "source closed"
		if reason != nil {
			reasonText = reason.Error()
		}
		wire, err := sseWire("close", closeEvent{Reason: reasonText})
		if err == nil {
			for _, sub := range h.subscribers {
				h.enqueueLocked(sub, wire)
			}
		}
		close(h.done)
	})
}

func (h *Hub) subscribe(kind streamKind) *subscriber {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.nextClient++
	capacity := h.config.ClientQueue + h.config.ReplayLimit
	sub := &subscriber{id: h.nextClient, kind: kind, events: make(chan []byte, capacity), done: make(chan struct{})}
	h.subscribers[sub.id] = sub
	if h.closed {
		if wire, err := sseWire("close", closeEvent{Reason: "source closed"}); err == nil {
			h.enqueueLocked(sub, wire)
		}
		return sub
	}
	events := h.tickEvents
	switch kind {
	case frameStream:
		events = h.frameEvents
	case growthStream:
		events = h.growthEvents
	}
	for _, event := range events {
		h.enqueueLocked(sub, event.wire)
	}
	return sub
}

func (h *Hub) unsubscribe(sub *subscriber) {
	h.mu.Lock()
	if current := h.subscribers[sub.id]; current == sub {
		delete(h.subscribers, sub.id)
	}
	h.mu.Unlock()
}

func (h *Hub) Metrics() Metrics {
	h.mu.Lock()
	defer h.mu.Unlock()
	metrics := h.metrics
	metrics.ActiveClients = len(h.subscribers)
	return metrics
}

func (h *Hub) Snapshot() Snapshot {
	h.mu.Lock()
	defer h.mu.Unlock()
	snapshot := Snapshot{
		Readout: cloneReadout(h.config.Readout), Groups: cloneGroups(h.config.Groups), Generation: h.generation,
		GrowthGeneration: h.growthGeneration, ReplayGrowth: []GrowthAuditEvent{},
		Metrics: h.metrics, Closed: h.closed,
	}
	snapshot.Metrics.ActiveClients = len(h.subscribers)
	if h.latestTick != nil {
		tick := cloneTick(*h.latestTick)
		snapshot.Tick = &tick
	}
	if h.latestFrame != nil {
		frame := cloneFrame(*h.latestFrame)
		snapshot.Frame = &frame
	}
	if h.latestGrowth != nil {
		event := cloneGrowthAuditEvent(*h.latestGrowth)
		snapshot.Growth = &event
	}
	for _, event := range h.tickEvents {
		if event.tick != nil {
			snapshot.ReplayTicks = append(snapshot.ReplayTicks, cloneTick(*event.tick))
		}
	}
	for _, event := range h.frameEvents {
		if event.frame != nil {
			snapshot.ReplayFrames = append(snapshot.ReplayFrames, cloneFrame(*event.frame))
		}
	}
	for _, event := range h.growthEvents {
		if event.growth != nil {
			snapshot.ReplayGrowth = append(snapshot.ReplayGrowth, cloneGrowthAuditEvent(*event.growth))
		}
	}
	return snapshot
}

type sourceOutcome struct {
	stream string
	err    error
}

func (h *Hub) Run(ctx context.Context, ticks TickSource, frames GameFrameSource, growthSources ...GrowthAuditSource) {
	if ctx == nil {
		ctx = context.Background()
	}
	if len(growthSources) > 1 {
		h.Close(fmt.Errorf("flyview: multiple growth sources supplied"))
		return
	}
	var growth GrowthAuditSource
	if len(growthSources) == 1 {
		growth = growthSources[0]
	}
	runContext, cancel := context.WithCancel(ctx)
	defer cancel()
	outcomes := make(chan sourceOutcome, 3)
	var workers sync.WaitGroup
	remaining := 0
	if ticks != nil {
		remaining++
		workers.Add(1)
		go func() {
			defer workers.Done()
			h.pumpTicks(runContext, ticks, outcomes)
		}()
	}
	if frames != nil {
		remaining++
		workers.Add(1)
		go func() {
			defer workers.Done()
			h.pumpFrames(runContext, frames, outcomes)
		}()
	}
	if growth != nil {
		remaining++
		workers.Add(1)
		go func() {
			defer workers.Done()
			h.pumpGrowth(runContext, growth, outcomes)
		}()
	}
	if remaining == 0 {
		h.Close(nil)
		return
	}
	contextDone := ctx.Done()
	hubDone := h.done
	for remaining > 0 {
		select {
		case outcome := <-outcomes:
			remaining--
			if outcome.err != nil {
				h.reportSourceFailure(outcome.stream, outcome.err)
				h.Close(outcome.err)
			} else {
				h.Close(nil)
			}
			cancel()
		case <-contextDone:
			h.Close(ctx.Err())
			cancel()
			contextDone = nil
		case <-hubDone:
			cancel()
			hubDone = nil
		}
	}
	workers.Wait()
}

func (h *Hub) pumpTicks(ctx context.Context, source TickSource, outcomes chan<- sourceOutcome) {
	events := source.Ticks(ctx)
	if events == nil {
		outcomes <- sourceOutcome{stream: "tick"}
		return
	}
	for {
		select {
		case <-ctx.Done():
			outcomes <- sourceOutcome{stream: "tick"}
			return
		case result, ok := <-events:
			if !ok {
				outcomes <- sourceOutcome{stream: "tick"}
				return
			}
			if result.Err != nil {
				outcomes <- sourceOutcome{stream: "tick", err: result.Err}
				return
			}
			if err := h.PublishTick(result.Tick); err != nil && errors.Is(err, ErrClosed) {
				outcomes <- sourceOutcome{stream: "tick"}
				return
			}
		}
	}
}

func (h *Hub) pumpFrames(ctx context.Context, source GameFrameSource, outcomes chan<- sourceOutcome) {
	events := source.Frames(ctx)
	if events == nil {
		outcomes <- sourceOutcome{stream: "frame"}
		return
	}
	for {
		select {
		case <-ctx.Done():
			outcomes <- sourceOutcome{stream: "frame"}
			return
		case result, ok := <-events:
			if !ok {
				outcomes <- sourceOutcome{stream: "frame"}
				return
			}
			if result.Err != nil {
				outcomes <- sourceOutcome{stream: "frame", err: result.Err}
				return
			}
			if err := h.PublishFrame(result.Frame); err != nil && errors.Is(err, ErrClosed) {
				outcomes <- sourceOutcome{stream: "frame"}
				return
			}
		}
	}
}
