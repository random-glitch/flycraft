package evolve

import (
	"fmt"
	"testing"
)

func TestDefaultManifestIsFrozenAndDisjoint(t *testing.T) {
	manifest := DefaultManifest()
	requireNoError(t, manifest.Validate())
	if manifest.Population != 20 || manifest.ParentCount != 4 || manifest.ChildrenPerParent != 5 {
		t.Fatalf("population controls: %+v", manifest)
	}
	if manifest.LifeTicks != 2400 || manifest.MaxGenerations != 100 || manifest.MutationEvents != 3 {
		t.Fatalf("life/generation/mutation controls: %+v", manifest)
	}
	if len(manifest.PracticeWorlds) != 4 || len(manifest.UnseenWorlds) != 30 {
		t.Fatalf("world counts: practice=%d unseen=%d", len(manifest.PracticeWorlds), len(manifest.UnseenWorlds))
	}
	practiceNames := make(map[string]bool)
	practiceSeeds := make(map[uint64]bool)
	for i, world := range manifest.PracticeWorlds {
		if world.Name != fmt.Sprintf("demo-practice-%02d", i+1) || world.Seed != uint64(1001+i) {
			t.Errorf("practice world %d: %+v", i, world)
		}
		practiceNames[world.Name] = true
		practiceSeeds[world.Seed] = true
	}
	for i, world := range manifest.UnseenWorlds {
		wantName := fmt.Sprintf("demo-unseen-%02d", i+1)
		if world.Name != wantName || world.Seed != uint64(9001+i) {
			t.Errorf("unseen world %d: got %+v want name %q seed %d", i, world, wantName, 9001+i)
		}
		if practiceNames[world.Name] || practiceSeeds[world.Seed] {
			t.Errorf("practice/unseen overlap at %+v", world)
		}
	}
}

func TestManifestRejectsPracticeUnseenOverlap(t *testing.T) {
	manifest := fixtureManifest()
	manifest.UnseenWorlds[0].Seed = manifest.PracticeWorlds[0].Seed
	if err := manifest.Validate(); err == nil {
		t.Fatal("overlapping world seed was accepted")
	}
	manifest = fixtureManifest()
	manifest.UnseenWorlds[0].Name = manifest.PracticeWorlds[0].Name
	if err := manifest.Validate(); err == nil {
		t.Fatal("overlapping world name was accepted")
	}
}
