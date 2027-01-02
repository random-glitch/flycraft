package flyview

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func testGrowthEvent(sequence uint64) GrowthAuditEvent {
	return GrowthAuditEvent{
		Sequence: sequence, Generation: 1, NewLife: false,
		Operation: GrowthOperationAdd, Kind: GrowthKindLink,
		LinkID: 8001, Source: 7001, Destination: 7002,
		Origin: "grown", CreationID: 8001, CreationSequence: 1,
		TimeMS: 300, Reason: "made-up link addition", Trigger: "made-up trigger",
	}
}

func testGrowthNeuronEvent(sequence uint64) GrowthAuditEvent {
	return GrowthAuditEvent{
		Sequence: sequence, Generation: 1, NewLife: false,
		Operation: GrowthOperationAdd, Kind: GrowthKindNeuron,
		NeuronID: 9001, Origin: "grown", CreationID: 9001, CreationSequence: 1,
		TimeMS: 500, Reason: "made-up neuron addition",
	}
}

func assertGrowthStateUnchanged(t *testing.T, hub *Hub, before Snapshot) {
	t.Helper()
	after := hub.Snapshot()
	if after.GrowthGeneration != before.GrowthGeneration || !reflect.DeepEqual(after.Growth, before.Growth) || !reflect.DeepEqual(after.ReplayGrowth, before.ReplayGrowth) || after.Metrics.PublishedGrowth != before.Metrics.PublishedGrowth {
		t.Fatalf("rejected growth event mutated last good state: before=%+v after=%+v", before, after)
	}
}

func TestValidateGrowthAuditRejectsMalformedEvents(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*GrowthAuditEvent)
	}{
		{"zero sequence", func(event *GrowthAuditEvent) { event.Sequence = 0 }},
		{"unsafe sequence", func(event *GrowthAuditEvent) { event.Sequence = MaxSafeInteger + 1 }},
		{"zero generation", func(event *GrowthAuditEvent) { event.Generation = 0 }},
		{"unsafe generation", func(event *GrowthAuditEvent) { event.Generation = MaxSafeInteger + 1 }},
		{"operation", func(event *GrowthAuditEvent) { event.Operation = "replace" }},
		{"kind", func(event *GrowthAuditEvent) { event.Kind = "synapse" }},
		{"origin", func(event *GrowthAuditEvent) { event.Origin = "unknown" }},
		{"reason", func(event *GrowthAuditEvent) { event.Reason = "" }},
		{"negative time", func(event *GrowthAuditEvent) { event.TimeMS = -1 }},
		{"unsafe time", func(event *GrowthAuditEvent) { event.TimeMS = int64(MaxSafeInteger) + 1 }},
		{"missing link ID", func(event *GrowthAuditEvent) { event.LinkID = 0 }},
		{"missing endpoint", func(event *GrowthAuditEvent) { event.Source = 0 }},
		{"neuron with link endpoint", func(event *GrowthAuditEvent) {
			neuron := testGrowthNeuronEvent(1)
			neuron.Source = 7001
			*event = neuron
		}},
		{"creation identity mismatch", func(event *GrowthAuditEvent) { event.CreationID = 8002 }},
		{"zero creation sequence", func(event *GrowthAuditEvent) { event.CreationSequence = 0 }},
		{"unsafe creation ID", func(event *GrowthAuditEvent) { event.CreationID = MaxSafeInteger + 1; event.LinkID = event.CreationID }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			event := testGrowthEvent(1)
			test.mutate(&event)
			if err := ValidateGrowthAudit(event); err == nil {
				t.Fatalf("accepted malformed growth event: %+v", event)
			}
		})
	}
	if err := ValidateGrowthAudit(testGrowthEvent(1)); err != nil {
		t.Fatalf("valid made-up link rejected: %v", err)
	}
	if err := ValidateGrowthAudit(testGrowthNeuronEvent(1)); err != nil {
		t.Fatalf("valid made-up neuron rejected: %v", err)
	}
	removed := testGrowthEvent(2)
	removed.Operation = GrowthOperationRemove
	if err := ValidateGrowthAudit(removed); err != nil {
		t.Fatalf("valid made-up removal rejected: %v", err)
	}
}

func TestGrowthPublicationRejectsWithoutChangingLastGoodState(t *testing.T) {
	hub := newTestHub(t, nil)
	if err := hub.PublishGrowthAudit(testGrowthEvent(1)); err != nil {
		t.Fatal(err)
	}
	if err := hub.PublishGrowthAudit(testGrowthEvent(2)); err != nil {
		t.Fatal(err)
	}
	before := hub.Snapshot()
	malformed := testGrowthEvent(3)
	malformed.Reason = ""
	if err := hub.PublishGrowthAudit(malformed); err == nil {
		t.Fatal("accepted malformed growth event")
	}
	assertGrowthStateUnchanged(t, hub, before)
	if err := hub.PublishGrowthAudit(testGrowthEvent(2)); err == nil {
		t.Fatal("accepted duplicate growth sequence")
	}
	assertGrowthStateUnchanged(t, hub, before)
	if err := hub.PublishGrowthAudit(testGrowthEvent(1)); err == nil {
		t.Fatal("accepted older growth sequence")
	}
	assertGrowthStateUnchanged(t, hub, before)
	laterWithoutLife := testGrowthEvent(1)
	laterWithoutLife.Generation = 2
	if err := hub.PublishGrowthAudit(laterWithoutLife); err == nil {
		t.Fatal("accepted later generation without new_life")
	}
	assertGrowthStateUnchanged(t, hub, before)
	sameLife := testGrowthEvent(3)
	sameLife.NewLife = true
	if err := hub.PublishGrowthAudit(sameLife); err == nil {
		t.Fatal("accepted same-generation new_life")
	}
	assertGrowthStateUnchanged(t, hub, before)
	if got := hub.Metrics(); got.MalformedGrowth != 5 || got.PublishedGrowth != 2 {
		t.Fatalf("growth rejection metrics = %+v", got)
	}
}

func TestGrowthNewLifeAndOldLifeReplay(t *testing.T) {
	hub := newTestHub(t, nil)
	if err := hub.PublishGrowthAudit(testGrowthEvent(1)); err != nil {
		t.Fatal(err)
	}
	next := testGrowthEvent(1)
	next.Generation = 2
	next.NewLife = true
	next.Reason = "made-up new life"
	if err := hub.PublishGrowthAudit(next); err != nil {
		t.Fatal(err)
	}
	snapshot := hub.Snapshot()
	if snapshot.GrowthGeneration != 2 || snapshot.Growth == nil || snapshot.Growth.Generation != 2 || len(snapshot.ReplayGrowth) != 1 || snapshot.ReplayGrowth[0].Generation != 2 {
		t.Fatalf("new-life growth state = %+v", snapshot)
	}
	before := hub.Snapshot()
	oldLife := testGrowthEvent(2)
	if err := hub.PublishGrowthAudit(oldLife); err == nil {
		t.Fatal("accepted old-life growth event after new life")
	}
	assertGrowthStateUnchanged(t, hub, before)
}

func TestGrowthReplayBoundsMetricsAndDeepCopies(t *testing.T) {
	hub := newTestHub(t, func(config *Config) {
		config.ReplayLimit = 2
		config.ClientQueue = 4
	})
	original := testGrowthEvent(1)
	if err := hub.PublishGrowthAudit(original); err != nil {
		t.Fatal(err)
	}
	original.Reason = "caller mutation"
	original.LinkID = 9999
	for sequence := uint64(2); sequence <= 3; sequence++ {
		if err := hub.PublishGrowthAudit(testGrowthEvent(sequence)); err != nil {
			t.Fatal(err)
		}
	}
	metrics := hub.Metrics()
	if metrics.PublishedGrowth != 3 || metrics.DroppedOldestGrowth != 1 {
		t.Fatalf("growth replay metrics = %+v", metrics)
	}
	snapshot := hub.Snapshot()
	if len(snapshot.ReplayGrowth) != 2 || snapshot.ReplayGrowth[0].Sequence != 2 || snapshot.ReplayGrowth[1].Sequence != 3 || snapshot.Growth == nil || snapshot.Growth.Sequence != 3 {
		t.Fatalf("growth replay = %+v", snapshot)
	}
	if snapshot.Growth.Reason != "made-up link addition" || snapshot.ReplayGrowth[0].LinkID != 8001 {
		t.Fatalf("growth event shares caller state: %+v", snapshot)
	}
	snapshot.Growth.Reason = "snapshot mutation"
	snapshot.ReplayGrowth[0].Reason = "snapshot mutation"
	snapshot.ReplayGrowth[0].LinkID = 9998
	fresh := hub.Snapshot()
	if fresh.Growth.Reason != "made-up link addition" || fresh.ReplayGrowth[0].Reason != "made-up link addition" || fresh.ReplayGrowth[0].LinkID != 8001 {
		t.Fatalf("snapshot mutation changed growth state: %+v", fresh)
	}
}

func TestGrowthGapIsLiveMetadataNotReplayEvent(t *testing.T) {
	hub := newTestHub(t, nil)
	if err := hub.PublishGrowthAudit(testGrowthEvent(1)); err != nil {
		t.Fatal(err)
	}
	if err := hub.PublishGrowthAudit(testGrowthEvent(3)); err != nil {
		t.Fatal(err)
	}
	snapshot := hub.Snapshot()
	if len(snapshot.ReplayGrowth) != 2 || snapshot.ReplayGrowth[0].Sequence != 1 || snapshot.ReplayGrowth[1].Sequence != 3 || snapshot.Metrics.SequenceGaps != 1 {
		t.Fatalf("growth gap state = %+v", snapshot)
	}
}

func TestGrowthSafeIntegerBoundaryIsAccepted(t *testing.T) {
	hub := newTestHub(t, nil)
	event := testGrowthEvent(MaxSafeInteger)
	event.Generation = MaxSafeInteger
	event.CreationSequence = MaxSafeInteger
	if err := hub.PublishGrowthAudit(event); err != nil {
		t.Fatalf("rejected maximum safe growth values: %v", err)
	}
}

type channelGrowthSource chan GrowthAuditResult

func (source channelGrowthSource) GrowthAudits(context.Context) <-chan GrowthAuditResult {
	return source
}

func TestRunInjectsFakeGrowthSource(t *testing.T) {
	hub := newTestHub(t, nil)
	growth := make(channelGrowthSource, 1)
	done := make(chan struct{})
	go func() {
		hub.Run(context.Background(), nil, nil, growth)
		close(done)
	}()
	growth <- GrowthAuditResult{Event: testGrowthEvent(1)}
	deadline := time.Now().Add(2 * time.Second)
	for hub.Metrics().PublishedGrowth != 1 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if hub.Snapshot().Growth == nil || hub.Snapshot().Growth.Sequence != 1 {
		t.Fatalf("fake growth source was not published: %+v", hub.Snapshot())
	}
	close(growth)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not stop after fake growth source closed")
	}
	if !hub.Snapshot().Closed {
		t.Fatal("hub remained open after growth source closed")
	}
}

func TestRunCancellationStopsGrowthPump(t *testing.T) {
	hub := newTestHub(t, nil)
	growth := make(channelGrowthSource)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		hub.Run(ctx, nil, nil, growth)
		close(done)
	}()
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not stop after growth-source cancellation")
	}
	if !hub.Snapshot().Closed {
		t.Fatal("hub remained open after growth-source cancellation")
	}
}

func TestRunReportsGrowthSourceFailure(t *testing.T) {
	hub := newTestHub(t, nil)
	growth := make(channelGrowthSource, 1)
	done := make(chan struct{})
	go func() {
		hub.Run(context.Background(), nil, nil, growth)
		close(done)
	}()
	growth <- GrowthAuditResult{Err: errors.New("made-up growth source failure")}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not stop after growth source failure")
	}
	if got := hub.Metrics(); got.SourceFailures != 1 || !hub.Snapshot().Closed {
		t.Fatalf("growth source failure state = %+v closed=%v", got, hub.Snapshot().Closed)
	}
}
