package grow

import (
	"errors"
	"testing"
)

func TestNeuronInitializationRejectionIsAtomic(t *testing.T) {
	engine := newFixture(t, ArmGrower)
	engine.lifetimeLinks = MaxTotalNewLinks - 4
	if err := engine.AddNeuron(300); !errors.Is(err, ErrCap) {
		t.Fatalf("initialization cap error = %v", err)
	}
	if totals := engine.Totals(); totals.AddedNeurons != 0 || totals.AddedLinks != MaxTotalNewLinks-4 || totals.PresentGrownLinks != 0 {
		t.Fatalf("partial initialization totals = %+v", totals)
	}
	for _, link := range engine.Links() {
		if link.Origin == OriginGrown {
			t.Fatalf("partial initialization link = %+v", link)
		}
	}
	additions, rejections := 0, 0
	for _, record := range engine.Audit() {
		if record.EventType == AuditLinkAdded || record.EventType == AuditNeuronAdded {
			additions++
		}
		if record.EventType == AuditRejected {
			rejections++
		}
	}
	if additions != 0 || rejections != 1 {
		t.Fatalf("atomic rejection audit additions/rejections = %d/%d", additions, rejections)
	}

	config := fixtureConfig(ArmGrower)
	config.Budget = &Budget{Links: 4, Neurons: 1}
	budgeted, err := NewEngine(config)
	if err != nil {
		t.Fatal(err)
	}
	if err := budgeted.AddNeuron(300); !errors.Is(err, ErrBudget) {
		t.Fatalf("initialization budget error = %v", err)
	}
	if totals := budgeted.Totals(); totals.AddedNeurons != 0 || totals.AddedLinks != 0 || totals.PresentGrownLinks != 0 {
		t.Fatalf("partial budget initialization totals = %+v", totals)
	}
}
