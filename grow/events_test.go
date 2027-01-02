package grow

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestPunishmentAndGrowthEventRequirement(t *testing.T) {
	engine := newFixture(t, ArmRewirer)
	recordCells(t, engine, 0, "demo-memory-02", "demo-steer-left")
	if err := engine.Advance(300); err != nil {
		t.Fatal(err)
	}
	if engine.Totals().AddedLinks != 0 {
		t.Fatal("time advancement grew a reward-triggered link")
	}
	if err := engine.Punishment(300); err != nil {
		t.Fatal(err)
	}
	if engine.Totals().AddedLinks != 1 {
		t.Fatalf("punishment did not grow one link: %+v", engine.Totals())
	}
	audit := engine.Audit()
	if len(audit) == 0 || !strings.Contains(audit[len(audit)-1].Trigger, "punishment") {
		t.Fatalf("punishment audit = %+v", audit)
	}

	withoutEvent := newFixture(t, ArmRewirer)
	err := withoutEvent.ApplyEvent(Event{
		TimeMS:          300,
		LinkSource:      "demo-memory-02",
		LinkDestination: "demo-steer-left",
	})
	if !errors.Is(err, ErrInvalidOperation) || withoutEvent.Totals().AddedLinks != 0 {
		t.Fatalf("request without reward error/totals = %v, %+v", err, withoutEvent.Totals())
	}

	grower := newFixture(t, ArmGrower)
	if err := grower.Punishment(300); err != nil {
		t.Fatal(err)
	}
	if grower.Totals().AddedNeurons != 1 || grower.Totals().AddedLinks != 5 {
		t.Fatalf("punishment neuron totals = %+v", grower.Totals())
	}
}

func TestDuplicateSmellFixtureIsRejected(t *testing.T) {
	config := fixtureConfig(ArmGrower)
	config.SmellInputs[1] = config.SmellInputs[0]
	if _, err := NewEngine(config); !errors.Is(err, ErrInvalidFixture) {
		t.Fatalf("duplicate smell fixture error = %v", err)
	}
}

func TestPerCellSlotsFreedWithoutLifetimeRefund(t *testing.T) {
	config := fixtureConfig(ArmRewirer)
	config.Links = nil
	config.EligibleSources = []string{"demo-memory-01"}
	for i := 0; i < 5; i++ {
		id := fmt.Sprintf("demo-slot-%02d", i)
		config.Neurons = append(config.Neurons, NeuronSpec{ID: id, Role: RoleExternal})
		config.EligibleDestinations = append(config.EligibleDestinations, id)
	}
	engine, err := NewEngine(config)
	if err != nil {
		t.Fatal(err)
	}
	cells := append([]string{"demo-memory-01"}, config.EligibleDestinations...)
	recordCells(t, engine, 0, cells...)
	for i := 0; i < MaxNewLinksPerCell; i++ {
		if err := engine.AddLink("demo-memory-01", config.EligibleDestinations[i], 300); err != nil {
			t.Fatal(err)
		}
	}
	ninth := config.EligibleDestinations[MaxNewLinksPerCell]
	recordCells(t, engine, 2400, "demo-memory-01", ninth)
	if err := engine.Advance(2500); err != nil {
		t.Fatal(err)
	}
	if engine.Totals().AddedLinks != MaxNewLinksPerCell || engine.Totals().PresentGrownLinks != 0 || engine.perCellNew["demo-memory-01"] != 0 {
		t.Fatalf("pruning accounting = %+v, per-cell %d", engine.Totals(), engine.perCellNew["demo-memory-01"])
	}
	if err := engine.AddLink("demo-memory-01", ninth, 2600); err != nil {
		t.Fatalf("freed per-cell slot was not reusable: %v", err)
	}
	if engine.Totals().AddedLinks != MaxNewLinksPerCell+1 || engine.Totals().PresentGrownLinks != 1 {
		t.Fatalf("lifetime/present accounting = %+v", engine.Totals())
	}
}

func TestGrowthOffDirectOperationIsRejected(t *testing.T) {
	config := fixtureConfig(ArmRewirer)
	config.Control = ControlGrowthOff
	engine, err := NewEngine(config)
	if err != nil {
		t.Fatal(err)
	}
	recordCells(t, engine, 0, "demo-memory-02", "demo-steer-left")
	if err := engine.AddLink("demo-memory-02", "demo-steer-left", 300); !errors.Is(err, ErrGrowthDisabled) {
		t.Fatalf("growth-off direct operation error = %v", err)
	}
}
