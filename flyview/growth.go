package flyview

import (
	"context"
	"errors"
	"fmt"
)

const (
	GrowthOperationAdd    = "add"
	GrowthOperationRemove = "remove"
	GrowthKindNeuron      = "neuron"
	GrowthKindLink        = "link"
)

type GrowthAuditEvent struct {
	Sequence         uint64 `json:"sequence"`
	Generation       uint64 `json:"generation"`
	NewLife          bool   `json:"new_life"`
	Operation        string `json:"operation"`
	Kind             string `json:"kind"`
	NeuronID         uint64 `json:"neuron_id,omitempty"`
	LinkID           uint64 `json:"link_id,omitempty"`
	Source           uint64 `json:"source,omitempty"`
	Destination      uint64 `json:"destination,omitempty"`
	Origin           string `json:"origin"`
	CreationID       uint64 `json:"creation_id"`
	CreationSequence uint64 `json:"creation_sequence"`
	TimeMS           int64  `json:"time_ms"`
	Reason           string `json:"reason"`
	Trigger          string `json:"trigger,omitempty"`
}

type GrowthAuditResult struct {
	Event GrowthAuditEvent
	Err   error
}

type GrowthAuditSource interface {
	GrowthAudits(context.Context) <-chan GrowthAuditResult
}

type GrowthAuditSourceFunc func(context.Context) <-chan GrowthAuditResult

func (f GrowthAuditSourceFunc) GrowthAudits(ctx context.Context) <-chan GrowthAuditResult {
	return f(ctx)
}

func cloneGrowthAuditEvent(input GrowthAuditEvent) GrowthAuditEvent {
	return input
}

func validGrowthID(value uint64) bool {
	return value > 0 && value <= MaxSafeInteger
}

func ValidateGrowthAudit(event GrowthAuditEvent) error {
	if err := validateSequence(event.Sequence); err != nil {
		return err
	}
	if err := validateGeneration(event.Generation); err != nil {
		return err
	}
	if event.Operation != GrowthOperationAdd && event.Operation != GrowthOperationRemove {
		return &ValidationError{Field: "operation", Reason: "must be add or remove"}
	}
	if event.Kind != GrowthKindNeuron && event.Kind != GrowthKindLink {
		return &ValidationError{Field: "kind", Reason: "must be neuron or link"}
	}
	switch event.Origin {
	case "original", "learned_original", "grown":
	default:
		return &ValidationError{Field: "origin", Reason: "unknown growth origin"}
	}
	if event.Reason == "" {
		return &ValidationError{Field: "reason", Reason: "is required"}
	}
	if event.TimeMS < 0 || event.TimeMS > int64(MaxSafeInteger) {
		return &ValidationError{Field: "time_ms", Reason: "must be a nonnegative JavaScript-safe integer"}
	}
	if !validGrowthID(event.CreationID) || !validGrowthID(event.CreationSequence) {
		return &ValidationError{Field: "creation identity", Reason: "IDs and creation sequence must be positive JavaScript-safe integers"}
	}
	switch event.Kind {
	case GrowthKindNeuron:
		if !validGrowthID(event.NeuronID) || event.LinkID != 0 || event.Source != 0 || event.Destination != 0 {
			return &ValidationError{Field: "neuron_id", Reason: "neuron events need one neuron ID and no link endpoints"}
		}
		if event.CreationID != event.NeuronID {
			return &ValidationError{Field: "creation_id", Reason: "must match the stable neuron ID"}
		}
	case GrowthKindLink:
		if !validGrowthID(event.LinkID) || event.NeuronID != 0 || !validGrowthID(event.Source) || !validGrowthID(event.Destination) {
			return &ValidationError{Field: "link_id", Reason: "link events need a link ID and two positive endpoints"}
		}
		if event.CreationID != event.LinkID {
			return &ValidationError{Field: "creation_id", Reason: "must match the stable link ID"}
		}
	}
	return nil
}

func (h *Hub) PublishGrowthAudit(input GrowthAuditEvent) error {
	event := cloneGrowthAuditEvent(input)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return ErrClosed
	}
	if err := ValidateGrowthAudit(event); err != nil {
		h.reportMalformedLocked(growthStream, event.Sequence, err)
		return err
	}
	if h.growthGeneration != 0 {
		if event.Generation < h.growthGeneration {
			err := &ValidationError{Field: "generation", Reason: fmt.Sprintf("got %d after generation %d", event.Generation, h.growthGeneration)}
			h.reportMalformedLocked(growthStream, event.Sequence, err)
			return err
		}
		if event.Generation > h.growthGeneration && !event.NewLife {
			err := &ValidationError{Field: "generation", Reason: "a later generation requires an explicit new_life event"}
			h.reportMalformedLocked(growthStream, event.Sequence, err)
			return err
		}
		if event.Generation == h.growthGeneration && event.NewLife {
			err := &ValidationError{Field: "new_life", Reason: "new_life must mark a later generation"}
			h.reportMalformedLocked(growthStream, event.Sequence, err)
			return err
		}
	}
	if h.haveGrowth && event.Generation == h.growthGeneration {
		if h.lastGrowth == MaxSafeInteger || event.Sequence <= h.lastGrowth {
			err := &ValidationError{Field: "sequence", Reason: fmt.Sprintf("got %d after %d; expected a later sequence", event.Sequence, h.lastGrowth)}
			h.reportMalformedLocked(growthStream, event.Sequence, err)
			return err
		}
		expected := h.lastGrowth + 1
		if event.Sequence > expected {
			missing := event.Sequence - expected
			h.metrics.SequenceGaps += missing
			h.emitGrowthLocked("gap", gapEvent{Stream: "growth", Previous: h.lastGrowth, Sequence: event.Sequence, Missing: missing}, nil, false)
		}
	}
	if event.Generation > h.growthGeneration {
		h.growthGeneration = event.Generation
		h.latestGrowth = nil
		h.haveGrowth = false
		h.lastGrowth = 0
		h.growthEvents = nil
	}
	latest := cloneGrowthAuditEvent(event)
	h.latestGrowth = &latest
	h.lastGrowth = event.Sequence
	h.growthGeneration = event.Generation
	h.haveGrowth = true
	h.metrics.PublishedGrowth++
	h.emitGrowthLocked("growth", event, &latest, true)
	return nil
}

func (h *Hub) pumpGrowth(ctx context.Context, source GrowthAuditSource, outcomes chan<- sourceOutcome) {
	events := source.GrowthAudits(ctx)
	if events == nil {
		outcomes <- sourceOutcome{stream: "growth"}
		return
	}
	for {
		select {
		case <-ctx.Done():
			outcomes <- sourceOutcome{stream: "growth"}
			return
		case result, ok := <-events:
			if !ok {
				outcomes <- sourceOutcome{stream: "growth"}
				return
			}
			if result.Err != nil {
				outcomes <- sourceOutcome{stream: "growth", err: result.Err}
				return
			}
			if err := h.PublishGrowthAudit(result.Event); err != nil && errors.Is(err, ErrClosed) {
				outcomes <- sourceOutcome{stream: "growth"}
				return
			}
		}
	}
}
