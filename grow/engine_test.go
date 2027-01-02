package grow

import (
	"errors"
	"fmt"
	"math/rand"
	"reflect"
	"testing"
)

func fixtureConfig(arm Arm) Config {
	return Config{
		Arm:  arm,
		Seed: 19,
		Neurons: []NeuronSpec{
			{ID: "demo-memory-01", Role: RoleMemory},
			{ID: "demo-memory-02", Role: RoleMemory},
			{ID: "demo-output-01", Role: RoleMemoryOutput},
			{ID: "demo-steer-left", Role: RoleExternal},
			{ID: "demo-walk-01", Role: RoleExternal},
			{ID: "demo-feed-01", Role: RoleExternal},
			{ID: "demo-smell-a", Role: RoleSmell},
			{ID: "demo-smell-b", Role: RoleSmell},
			{ID: "demo-smell-c", Role: RoleSmell},
			{ID: "demo-smell-d", Role: RoleSmell},
			{ID: "demo-appetite", Role: RoleAppetite},
		},
		Links: []LinkSpec{
			{ID: "demo-learnable-original", Source: "demo-memory-01", Destination: "demo-output-01", Strength: 4, Learnable: true},
			{ID: "demo-appetite-original", Source: "demo-memory-01", Destination: "demo-appetite", Strength: 7, Appetite: true},
		},
		EligibleSources:      []string{"demo-memory-01", "demo-memory-02"},
		EligibleDestinations: []string{"demo-output-01", "demo-steer-left", "demo-walk-01", "demo-feed-01"},
		SmellInputs:          []string{"demo-smell-a", "demo-smell-b", "demo-smell-c", "demo-smell-d"},
		SpareNeurons:         []string{"demo-neuron-01", "demo-neuron-02", "demo-neuron-03"},
	}
}

func newFixture(t *testing.T, arm Arm) *Engine {
	t.Helper()
	engine, err := NewEngine(fixtureConfig(arm))
	if err != nil {
		t.Fatal(err)
	}
	return engine
}

func recordCells(t *testing.T, engine *Engine, timeMS int64, cells ...string) {
	t.Helper()
	spikes := make(map[string]int, len(cells))
	for _, cell := range cells {
		spikes[cell] = 1
	}
	if err := engine.RecordSpikes(timeMS, spikes); err != nil {
		t.Fatal(err)
	}
}

func findGrownLink(t *testing.T, engine *Engine, source, destination string) Link {
	t.Helper()
	for _, link := range engine.Links() {
		if link.Origin == OriginGrown && link.Source == source && link.Destination == destination {
			return link
		}
	}
	t.Fatalf("no grown link %s -> %s", source, destination)
	return Link{}
}

func TestArmModesAndLearningBoundary(t *testing.T) {
	learner := newFixture(t, ArmLearner)
	if err := learner.LearnLink("demo-learnable-original", 3); err != nil {
		t.Fatal(err)
	}
	if link, _ := learner.Link("demo-learnable-original"); link.Strength != 7 {
		t.Fatalf("learned original strength = %d, want 7", link.Strength)
	}
	if err := learner.LearnLink("demo-appetite-original", 1); !errors.Is(err, ErrInvalidOperation) {
		t.Fatalf("non-learnable original learning error = %v", err)
	}
	recordCells(t, learner, 0, "demo-memory-02", "demo-steer-left")
	if err := learner.AddLink("demo-memory-02", "demo-steer-left", 300); !errors.Is(err, ErrArmNotAllowed) {
		t.Fatalf("Learner AddLink error = %v", err)
	}
	if err := learner.AddNeuron(300); !errors.Is(err, ErrArmNotAllowed) {
		t.Fatalf("Learner AddNeuron error = %v", err)
	}
	if err := learner.Reward(300); err != nil {
		t.Fatal(err)
	}
	if totals := learner.Totals(); totals.AddedLinks != 0 || totals.AddedNeurons != 0 {
		t.Fatalf("Learner growth totals = %+v", totals)
	}

	rewirer := newFixture(t, ArmRewirer)
	recordCells(t, rewirer, 0, "demo-memory-02", "demo-steer-left")
	if err := rewirer.AddLink("demo-memory-02", "demo-steer-left", 300); err != nil {
		t.Fatal(err)
	}
	grown := findGrownLink(t, rewirer, "demo-memory-02", "demo-steer-left")
	if grown.Strength != InitialLinkStrength || grown.InitialStrength != InitialLinkStrength || grown.Origin != OriginGrown {
		t.Fatalf("grown link = %+v", grown)
	}
	if err := rewirer.LearnLink(grown.ID, 2); err != nil {
		t.Fatal(err)
	}
	if err := rewirer.AddNeuron(300); !errors.Is(err, ErrArmNotAllowed) {
		t.Fatalf("Rewirer AddNeuron error = %v", err)
	}

	grower := newFixture(t, ArmGrower)
	if err := grower.AddNeuron(300); err != nil {
		t.Fatal(err)
	}
	if totals := grower.Totals(); totals.AddedNeurons != 1 || totals.AddedLinks != 5 || totals.InitializationLinks != 5 {
		t.Fatalf("Grower initialization totals = %+v", totals)
	}
	neuron, ok := grower.Neuron("demo-neuron-01")
	if !ok || neuron.Origin != OriginGrown || neuron.Role != RoleMemory {
		t.Fatalf("grown neuron = %+v, %v", neuron, ok)
	}
	incoming, outgoing := 0, 0
	for _, link := range grower.Links() {
		if link.Origin != OriginGrown {
			continue
		}
		if link.Destination == neuron.ID {
			incoming++
			if link.Source == "" || link.Strength != 1 {
				t.Fatalf("initialization input = %+v", link)
			}
		}
		if link.Source == neuron.ID {
			outgoing++
			if link.Destination == "" || link.Strength != 1 {
				t.Fatalf("initialization output = %+v", link)
			}
		}
	}
	if incoming != 3 || outgoing != 2 {
		t.Fatalf("initialization incoming/outgoing = %d/%d, want 3/2", incoming, outgoing)
	}
	recordCells(t, grower, 500, "demo-memory-02", "demo-steer-left")
	if err := grower.AddLink("demo-memory-02", "demo-steer-left", 600); err != nil {
		t.Fatal(err)
	}
	if err := grower.Advance(5000); err != nil {
		t.Fatal(err)
	}
	for _, link := range grower.Links() {
		if link.Origin != OriginGrown && link.Removed {
			t.Fatalf("original link was removed: %+v", link)
		}
	}
	for _, neuron := range grower.Neurons() {
		if neuron.Origin == OriginOriginal && neuron.Removed {
			t.Fatalf("original neuron was removed: %+v", neuron)
		}
	}
}

func TestRewardActivityWindowBoundaries(t *testing.T) {
	tests := []struct {
		name       string
		sourceTime int64
		destTime   int64
		eventTime  int64
		wantError  error
	}{
		{name: "lower_bound", sourceTime: 0, destTime: 0, eventTime: 300},
		{name: "too_old", sourceTime: 0, destTime: 0, eventTime: 301, wantError: ErrActivity},
		{name: "same_timestamp_is_not_preceding", sourceTime: 300, destTime: 300, eventTime: 300, wantError: ErrActivity},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			engine := newFixture(t, ArmRewirer)
			recordCells(t, engine, test.sourceTime, "demo-memory-02")
			recordCells(t, engine, test.destTime, "demo-steer-left")
			err := engine.AddLink("demo-memory-02", "demo-steer-left", test.eventTime)
			if test.wantError != nil {
				if !errors.Is(err, test.wantError) {
					t.Fatalf("AddLink error = %v, want %v", err, test.wantError)
				}
				if engine.Totals().AddedLinks != 0 {
					t.Fatalf("rejected operation added links: %+v", engine.Totals())
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}

	engine := newFixture(t, ArmRewirer)
	recordCells(t, engine, 0, "demo-steer-left")
	if err := engine.AddLink("demo-memory-02", "demo-steer-left", 300); !errors.Is(err, ErrActivity) {
		t.Fatalf("missing source activity error = %v", err)
	}
}

func TestNeuronActivityWindowAndInitialization(t *testing.T) {
	engine := newFixture(t, ArmGrower)
	recordCells(t, engine, 0, "demo-smell-a")
	if err := engine.AddNeuron(300); err != nil {
		t.Fatalf("external-only activity blocked neuron addition: %v", err)
	}

	blocked := newFixture(t, ArmGrower)
	recordCells(t, blocked, 0, "demo-memory-01")
	if err := blocked.AddNeuron(300); !errors.Is(err, ErrActivity) {
		t.Fatalf("memory activity error = %v", err)
	}
	if err := blocked.AddNeuron(301); err != nil {
		t.Fatalf("window did not expire: %v", err)
	}
	if totals := blocked.Totals(); totals.AddedNeurons != 1 || totals.AddedLinks != 5 {
		t.Fatalf("blocked-then-expired totals = %+v", totals)
	}
}

func TestPerCellCapsIncomingAndOutgoing(t *testing.T) {
	outgoing := fixtureConfig(ArmRewirer)
	outgoing.Links = nil
	outgoing.EligibleSources = []string{"demo-memory-01"}
	for i := 0; i < 5; i++ {
		id := fmt.Sprintf("demo-extra-%02d", i)
		outgoing.Neurons = append(outgoing.Neurons, NeuronSpec{ID: id, Role: RoleExternal})
		outgoing.EligibleDestinations = append(outgoing.EligibleDestinations, id)
	}
	engine, err := NewEngine(outgoing)
	if err != nil {
		t.Fatal(err)
	}
	cells := []string{"demo-memory-01"}
	cells = append(cells, outgoing.EligibleDestinations...)
	recordCells(t, engine, 0, cells...)
	for i, destination := range outgoing.EligibleDestinations {
		err := engine.AddLink("demo-memory-01", destination, 300)
		if i < MaxNewLinksPerCell && err != nil {
			t.Fatalf("addition %d failed: %v", i, err)
		}
		if i == MaxNewLinksPerCell && !errors.Is(err, ErrCap) {
			t.Fatalf("ninth outgoing addition error = %v", err)
		}
	}
	if engine.Totals().AddedLinks != MaxNewLinksPerCell || engine.perCellNew["demo-memory-01"] != MaxNewLinksPerCell {
		t.Fatalf("outgoing cap state = %+v, per-cell %d", engine.Totals(), engine.perCellNew["demo-memory-01"])
	}

	incoming := fixtureConfig(ArmRewirer)
	incoming.Links = nil
	incoming.EligibleDestinations = []string{"demo-steer-left"}
	incoming.EligibleSources = []string{"demo-memory-01", "demo-memory-02"}
	for i := 0; i < 7; i++ {
		id := fmt.Sprintf("demo-source-%02d", i)
		incoming.Neurons = append(incoming.Neurons, NeuronSpec{ID: id, Role: RoleMemory})
		incoming.EligibleSources = append(incoming.EligibleSources, id)
	}
	incomingEngine, err := NewEngine(incoming)
	if err != nil {
		t.Fatal(err)
	}
	cells = []string{"demo-steer-left"}
	cells = append(cells, incoming.EligibleSources...)
	recordCells(t, incomingEngine, 0, cells...)
	for i, source := range incoming.EligibleSources {
		err := incomingEngine.AddLink(source, "demo-steer-left", 300)
		if i < MaxNewLinksPerCell && err != nil {
			t.Fatalf("incoming addition %d failed: %v", i, err)
		}
		if i == MaxNewLinksPerCell && !errors.Is(err, ErrCap) {
			t.Fatalf("ninth incoming addition error = %v", err)
		}
	}
	if incomingEngine.perCellNew["demo-steer-left"] != MaxNewLinksPerCell {
		t.Fatalf("incoming per-cell count = %d", incomingEngine.perCellNew["demo-steer-left"])
	}
}

func TestTotalAndNeuronCapsAndCheckpointValidation(t *testing.T) {
	links := newFixture(t, ArmRewirer)
	links.lifetimeLinks = MaxTotalNewLinks - 1
	links.presentLinks = MaxTotalNewLinks - 1
	recordCells(t, links, 0, "demo-memory-02", "demo-steer-left", "demo-walk-01")
	if err := links.AddLink("demo-memory-02", "demo-steer-left", 300); err != nil {
		t.Fatal(err)
	}
	if links.Totals().AddedLinks != MaxTotalNewLinks || links.Totals().PresentGrownLinks != MaxTotalNewLinks {
		t.Fatalf("total cap boundary = %+v", links.Totals())
	}
	if err := links.AddLink("demo-memory-02", "demo-walk-01", 300); !errors.Is(err, ErrCap) {
		t.Fatalf("total cap error = %v", err)
	}

	neurons := newFixture(t, ArmGrower)
	neurons.lifetimeNeurons = MaxGrownNeurons - 1
	neurons.presentNeurons = MaxGrownNeurons - 1
	if err := neurons.AddNeuron(300); err != nil {
		t.Fatal(err)
	}
	if neurons.Totals().AddedNeurons != MaxGrownNeurons || neurons.Totals().PresentGrownNeurons != MaxGrownNeurons {
		t.Fatalf("neuron cap boundary = %+v", neurons.Totals())
	}
	if err := neurons.AddNeuron(600); !errors.Is(err, ErrCap) {
		t.Fatalf("neuron cap error = %v", err)
	}

	present := newFixture(t, ArmGrower)
	present.presentNeurons = MaxGrownNeurons
	if err := present.AddNeuron(300); !errors.Is(err, ErrCap) {
		t.Fatalf("present-neuron cap error = %v", err)
	}

	checkpoint := newFixture(t, ArmRewirer)
	checkpoint.perCellNew["demo-memory-01"] = MaxNewLinksPerCell + 1
	if err := checkpoint.Advance(CheckpointIntervalMS); !errors.Is(err, ErrCap) {
		t.Fatalf("checkpoint cap error = %v", err)
	}
}

func TestOverallFiringStopBoundaries(t *testing.T) {
	exact := newFixture(t, ArmRewirer)
	if err := exact.RecordSpikes(0, map[string]int{"demo-memory-01": 5000}); err != nil {
		t.Fatal(err)
	}
	if err := exact.Advance(50); err != nil {
		t.Fatal(err)
	}
	if err := exact.RecordSpikes(50, map[string]int{"demo-memory-01": 5000}); err != nil {
		t.Fatal(err)
	}
	if err := exact.Advance(100); err != nil {
		t.Fatal(err)
	}
	if exact.FiringStopped() {
		t.Fatal("threshold value stopped growth")
	}

	stopped := newFixture(t, ArmRewirer)
	if err := stopped.RecordSpikes(0, map[string]int{"demo-memory-01": 5001}); err != nil {
		t.Fatal(err)
	}
	if err := stopped.Advance(50); err != nil {
		t.Fatal(err)
	}
	if stopped.FiringStopped() {
		t.Fatal("one high window stopped growth")
	}
	if err := stopped.RecordSpikes(50, map[string]int{"demo-memory-01": 5001}); err != nil {
		t.Fatal(err)
	}
	if err := stopped.Advance(100); err != nil {
		t.Fatal(err)
	}
	if !stopped.FiringStopped() {
		t.Fatal("two high windows did not stop growth")
	}
	recordCells(t, stopped, 200, "demo-memory-02", "demo-steer-left")
	if err := stopped.AddLink("demo-memory-02", "demo-steer-left", 300); !errors.Is(err, ErrFiringStop) {
		t.Fatalf("stopped addition error = %v", err)
	}
	if err := stopped.LearnLink("demo-learnable-original", 1); err != nil {
		t.Fatalf("learning stopped with growth: %v", err)
	}
	if err := stopped.Advance(1000); err != nil {
		t.Fatal(err)
	}
	if !stopped.FiringStopped() {
		t.Fatal("firing stop reset automatically")
	}

	reset := newFixture(t, ArmRewirer)
	if err := reset.RecordSpikes(0, map[string]int{"demo-memory-01": 5001}); err != nil {
		t.Fatal(err)
	}
	if err := reset.Advance(50); err != nil {
		t.Fatal(err)
	}
	if err := reset.Advance(100); err != nil {
		t.Fatal(err)
	}
	if err := reset.RecordSpikes(100, map[string]int{"demo-memory-01": 5001}); err != nil {
		t.Fatal(err)
	}
	if err := reset.Advance(150); err != nil {
		t.Fatal(err)
	}
	if reset.FiringStopped() {
		t.Fatal("nonconsecutive high windows stopped growth")
	}
}

func TestFiringStopDoesNotDisablePruning(t *testing.T) {
	engine := newFixture(t, ArmRewirer)
	recordCells(t, engine, 0, "demo-memory-02", "demo-steer-left")
	if err := engine.AddLink("demo-memory-02", "demo-steer-left", 300); err != nil {
		t.Fatal(err)
	}
	grown := findGrownLink(t, engine, "demo-memory-02", "demo-steer-left")
	if err := engine.RecordSpikes(300, map[string]int{"demo-memory-01": 5001}); err != nil {
		t.Fatal(err)
	}
	if err := engine.RecordSpikes(350, map[string]int{"demo-memory-01": 5001}); err != nil {
		t.Fatal(err)
	}
	if err := engine.Advance(400); err != nil {
		t.Fatal(err)
	}
	if !engine.FiringStopped() {
		t.Fatal("firing stop did not trigger")
	}
	if err := engine.Advance(2500); err != nil {
		t.Fatal(err)
	}
	if link, _ := engine.Link(grown.ID); !link.Removed {
		t.Fatal("pruning stopped with growth additions")
	}
}

func TestGrownLinkPruningAndOriginalProtection(t *testing.T) {
	engine := newFixture(t, ArmRewirer)
	recordCells(t, engine, 200, "demo-memory-02", "demo-steer-left")
	if err := engine.AddLink("demo-memory-02", "demo-steer-left", 500); err != nil {
		t.Fatal(err)
	}
	grown := findGrownLink(t, engine, "demo-memory-02", "demo-steer-left")
	if err := engine.Advance(2000); err != nil {
		t.Fatal(err)
	}
	if link, _ := engine.Link(grown.ID); link.Removed {
		t.Fatal("grown link removed before minimum age")
	}
	if err := engine.Advance(2500); err != nil {
		t.Fatal(err)
	}
	if link, _ := engine.Link(grown.ID); !link.Removed {
		t.Fatal("unused grown link was not removed at minimum age")
	}
	for _, link := range engine.Links() {
		if link.Origin != OriginGrown && link.Removed {
			t.Fatalf("original link pruned: %+v", link)
		}
	}
	for _, neuron := range engine.Neurons() {
		if neuron.Origin == OriginOriginal && neuron.Removed {
			t.Fatalf("original neuron pruned: %+v", neuron)
		}
	}
}

func TestQualifyingUseRequiresSameFiringWindow(t *testing.T) {
	for _, test := range []struct {
		name        string
		destination int64
		wantRemoved bool
	}{
		{name: "same_window", destination: 1000, wantRemoved: false},
		{name: "different_windows", destination: 1050, wantRemoved: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			engine := newFixture(t, ArmRewirer)
			recordCells(t, engine, 200, "demo-memory-02", "demo-steer-left")
			if err := engine.AddLink("demo-memory-02", "demo-steer-left", 500); err != nil {
				t.Fatal(err)
			}
			grown := findGrownLink(t, engine, "demo-memory-02", "demo-steer-left")
			recordCells(t, engine, 1000, "demo-memory-02")
			recordCells(t, engine, test.destination, "demo-steer-left")
			if err := engine.Advance(2500); err != nil {
				t.Fatal(err)
			}
			link, _ := engine.Link(grown.ID)
			if link.Removed != test.wantRemoved {
				t.Fatalf("removed = %v, want %v", link.Removed, test.wantRemoved)
			}
			if !test.wantRemoved {
				if err := engine.Advance(3000); err != nil {
					t.Fatal(err)
				}
				if err := engine.Advance(3500); err != nil {
					t.Fatal(err)
				}
				link, _ = engine.Link(grown.ID)
				if !link.Removed {
					t.Fatal("link survived after qualifying use left trailing window")
				}
			}
		})
	}
}

func TestNeuronPruningAndCascadeAudit(t *testing.T) {
	engine := newFixture(t, ArmGrower)
	if err := engine.ApplyEvent(Event{TimeMS: 500, Generation: 7, Reward: true}); err != nil {
		t.Fatal(err)
	}
	neuron, _ := engine.Neuron("demo-neuron-01")
	if err := engine.Advance(4000); err != nil {
		t.Fatal(err)
	}
	if current, _ := engine.Neuron(neuron.ID); current.Removed {
		t.Fatal("grown neuron removed before minimum age")
	}
	if err := engine.Advance(4500); err != nil {
		t.Fatal(err)
	}
	if current, _ := engine.Neuron(neuron.ID); !current.Removed {
		t.Fatal("unused grown neuron was not removed")
	}
	audit := engine.Audit()
	additions := make(map[string]AuditRecord)
	removals := 0
	for _, record := range audit {
		if record.Generation != 7 || record.Tick != record.TimeMS/FiringWindowMS {
			t.Fatalf("audit time/generation = %+v", record)
		}
		switch record.EventType {
		case AuditLinkAdded, AuditNeuronAdded:
			additions[record.CreationID] = record
		case AuditLinkRemoved, AuditNeuronRemoved:
			removals++
			created, ok := additions[record.CreationID]
			if !ok || created.Sequence != record.CreationSequence {
				t.Fatalf("removal creation identity = %+v", record)
			}
		}
	}
	if removals < 6 {
		t.Fatalf("removal audit count = %d, want at least 6", removals)
	}

	cascade := newFixture(t, ArmGrower)
	if err := cascade.AddNeuron(500); err != nil {
		t.Fatal(err)
	}
	if err := cascade.Advance(2500); err != nil {
		t.Fatal(err)
	}
	cascade.commitLink("demo-neuron-01", "demo-feed-01", 4400, "test_young_link", "test")
	if err := cascade.Advance(4500); err != nil {
		t.Fatal(err)
	}
	foundCascade := false
	for _, record := range cascade.Audit() {
		if record.EventType == AuditLinkRemoved && record.Reason == "incident_to_removed_grown_neuron" {
			foundCascade = true
		}
	}
	if !foundCascade {
		t.Fatal("neuron removal did not audit its young grown link removal")
	}

	fired := newFixture(t, ArmGrower)
	if err := fired.AddNeuron(500); err != nil {
		t.Fatal(err)
	}
	recordCells(t, fired, 4000, "demo-neuron-01")
	if err := fired.Advance(4500); err != nil {
		t.Fatal(err)
	}
	if neuron, _ := fired.Neuron("demo-neuron-01"); neuron.Removed {
		t.Fatal("neuron with a spike in the trailing window was removed as unused")
	}
}

func TestNeuronPruningUsesTrailingSpikeWindow(t *testing.T) {
	for _, test := range []struct {
		name        string
		spikeTime   int64
		wantRemoved bool
	}{
		{name: "recent_spike_blocks_removal", spikeTime: 4000, wantRemoved: false},
		{name: "older_spike_allows_removal", spikeTime: 1000, wantRemoved: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			engine := newFixture(t, ArmGrower)
			if err := engine.AddNeuron(500); err != nil {
				t.Fatal(err)
			}
			recordCells(t, engine, test.spikeTime, "demo-neuron-01")
			if err := engine.Advance(4500); err != nil {
				t.Fatal(err)
			}
			neuron, _ := engine.Neuron("demo-neuron-01")
			if neuron.Removed != test.wantRemoved {
				t.Fatalf("removed = %v, want %v (cumulative spikes %d)", neuron.Removed, test.wantRemoved, neuron.Spikes)
			}
		})
	}
}

func TestDeterministicRandomChoicesAndAppendOnlyAudit(t *testing.T) {
	firstConfig := fixtureConfig(ArmGrower)
	firstConfig.Seed = 123
	firstConfig.Random = rand.New(rand.NewSource(123))
	secondConfig := fixtureConfig(ArmGrower)
	secondConfig.Seed = 123
	secondConfig.Random = rand.New(rand.NewSource(123))
	first, err := NewEngine(firstConfig)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewEngine(secondConfig)
	if err != nil {
		t.Fatal(err)
	}
	for _, engine := range []*Engine{first, second} {
		if err := engine.ApplyEvent(Event{TimeMS: 300, Generation: 2, Reward: true}); err != nil {
			t.Fatal(err)
		}
	}
	if !reflect.DeepEqual(first.Links(), second.Links()) || !reflect.DeepEqual(first.Audit(), second.Audit()) {
		t.Fatal("same injected random source produced different growth")
	}

	before := first.Audit()
	if len(before) != 6 {
		t.Fatalf("addition audit length = %d, want 6", len(before))
	}
	for i, record := range before {
		if record.Sequence != uint64(i+1) {
			t.Fatalf("audit sequence at %d = %d", i, record.Sequence)
		}
	}
	if err := first.Advance(4500); err != nil {
		t.Fatal(err)
	}
	after := first.Audit()
	if len(after) <= len(before) || !reflect.DeepEqual(before, after[:len(before)]) {
		t.Fatal("existing audit records changed during append")
	}
	for i := 1; i < len(after); i++ {
		if after[i].Sequence <= after[i-1].Sequence {
			t.Fatalf("nonmonotonic audit sequences at %d", i)
		}
	}
	mutated := first.Audit()
	originalReason := mutated[0].Reason
	mutated[0].Reason = "caller mutation"
	if first.Audit()[0].Reason != originalReason {
		t.Fatal("caller mutated internal audit")
	}
	links := first.Links()
	originalStrength := links[0].Strength
	links[0].Strength = 999
	if current, _ := first.Link(links[0].ID); current.Strength != originalStrength {
		t.Fatal("caller mutated internal link snapshot")
	}
}

func TestRejectedOperationDoesNotRetryAnotherEndpoint(t *testing.T) {
	engine := newFixture(t, ArmRewirer)
	engine.perCellNew["demo-memory-01"] = MaxNewLinksPerCell
	recordCells(t, engine, 0, "demo-memory-01", "demo-memory-02", "demo-steer-left", "demo-walk-01")
	if err := engine.Reward(300); !errors.Is(err, ErrCap) {
		t.Fatalf("reward error = %v, want cap rejection", err)
	}
	if engine.Totals().AddedLinks != 0 {
		t.Fatalf("rejected reward retried another endpoint: %+v", engine.Totals())
	}
	rejected := 0
	for _, record := range engine.Audit() {
		if record.EventType == AuditLinkAdded {
			t.Fatalf("unexpected link addition after rejection: %+v", record)
		}
		if record.EventType == AuditRejected {
			rejected++
		}
	}
	if rejected != 1 {
		t.Fatalf("rejection audit count = %d, want 1", rejected)
	}
}
