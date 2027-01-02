package grow

import (
	"reflect"
	"strings"
	"testing"
)

func runRewardSchedule(t *testing.T, engine *Engine, times ...int64) {
	t.Helper()
	for _, timeMS := range times {
		cells := append(cloneStrings(engine.eligibleSources), engine.eligibleDestinations...)
		recordCells(t, engine, timeMS-100, cells...)
		if err := engine.Reward(timeMS); err != nil {
			t.Fatal(err)
		}
	}
}

func runGrowerControlSchedule(t *testing.T, engine *Engine) {
	t.Helper()
	if err := engine.Reward(300); err != nil {
		t.Fatal(err)
	}
	recordCells(t, engine, 500, "demo-memory-01", "demo-steer-left")
	if err := engine.Reward(600); err != nil {
		t.Fatal(err)
	}
	if err := engine.Reward(900); err != nil {
		t.Fatal(err)
	}
	recordCells(t, engine, 1100, "demo-memory-02", "demo-walk-01")
	if err := engine.Reward(1200); err != nil {
		t.Fatal(err)
	}
}

func newControlFixture(t *testing.T, arm Arm, control Control) *Engine {
	t.Helper()
	config := fixtureConfig(arm)
	config.Control = control
	engine, err := NewEngine(config)
	if err != nil {
		t.Fatal(err)
	}
	return engine
}

func matchedFairControlPair(t *testing.T, rewirerControl, growerControl Control) (*Engine, *Engine) {
	t.Helper()
	rewirer := newControlFixture(t, ArmRewirer, rewirerControl)
	grower := newControlFixture(t, ArmGrower, growerControl)
	for _, engine := range []*Engine{rewirer, grower} {
		recordCells(t, engine, 0, "demo-memory-02", "demo-steer-left")
		if err := engine.AddLink("demo-memory-02", "demo-steer-left", 300); err != nil {
			t.Fatal(err)
		}
	}
	if rewirer.Totals().AddedLinks != grower.Totals().AddedLinks {
		t.Fatalf("fair control fixture totals = %+v versus %+v", rewirer.Totals(), grower.Totals())
	}
	return rewirer, grower
}

func TestGrowthOffAndRandomLinkControl(t *testing.T) {
	offConfig := fixtureConfig(ArmLearner)
	offConfig.Control = ControlGrowthOff
	off, err := NewEngine(offConfig)
	if err != nil {
		t.Fatal(err)
	}
	recordCells(t, off, 0, "demo-memory-01", "demo-memory-02", "demo-steer-left")
	if err := off.Reward(300); err != nil {
		t.Fatal(err)
	}
	if err := off.Advance(5000); err != nil {
		t.Fatal(err)
	}
	if result := CompareGrowthOff(off); !result.Complete {
		t.Fatalf("growth-off comparison = %+v", result)
	}

	experimental := newFixture(t, ArmRewirer)
	randomConfig := fixtureConfig(ArmRewirer)
	randomConfig.Control = ControlRandomLinks
	randomConfig.Seed = 77
	random, err := NewEngine(randomConfig)
	if err != nil {
		t.Fatal(err)
	}
	runRewardSchedule(t, experimental, 300, 600, 900)
	runRewardSchedule(t, random, 300, 600, 900)
	if experimental.Totals().AddedLinks == 0 || random.Totals().AddedLinks == 0 {
		t.Fatal("random-link control did not grow")
	}
	if result := CompareRandomControl(experimental, random, false); !result.Complete {
		t.Fatalf("random-link comparison = %+v", result)
	}
	if random.Totals().AddedNeurons != 0 {
		t.Fatalf("random-link control added neurons: %+v", random.Totals())
	}
}

func TestRandomGrowerMatchesLinksAndNeurons(t *testing.T) {
	experimental := newFixture(t, ArmGrower)
	randomConfig := fixtureConfig(ArmGrower)
	randomConfig.Control = ControlRandomGrower
	randomConfig.Seed = 88
	random, err := NewEngine(randomConfig)
	if err != nil {
		t.Fatal(err)
	}
	runGrowerControlSchedule(t, experimental)
	runGrowerControlSchedule(t, random)
	if experimental.Totals().AddedLinks != 12 || random.Totals().AddedLinks != 12 {
		t.Fatalf("random-Grower link totals = %+v versus %+v", experimental.Totals(), random.Totals())
	}
	if experimental.Totals().AddedNeurons != 2 || random.Totals().AddedNeurons != 2 {
		t.Fatalf("random-Grower neuron totals = %+v versus %+v", experimental.Totals(), random.Totals())
	}
	if result := CompareRandomControl(experimental, random, true); !result.Complete {
		t.Fatalf("random-Grower comparison = %+v", result)
	}
}

func TestFairMatchingIncludesInitializationLinksOrIsIncomplete(t *testing.T) {
	rewirer := newFixture(t, ArmRewirer)
	recordCells(t, rewirer, 0, "demo-memory-02", "demo-output-01", "demo-steer-left", "demo-walk-01", "demo-feed-01")
	for _, destination := range rewirer.eligibleDestinations {
		if err := rewirer.AddLink("demo-memory-02", destination, 300); err != nil {
			t.Fatal(err)
		}
	}
	grower := newFixture(t, ArmGrower)
	if err := grower.AddNeuron(300); err != nil {
		t.Fatal(err)
	}
	if grower.Totals().InitializationLinks != 5 || grower.Totals().AddedLinks != 5 {
		t.Fatalf("Grower initialization totals = %+v", grower.Totals())
	}
	if result := CompareFair(rewirer, grower); result.Complete || !strings.Contains(result.Reason, "link totals differ") {
		t.Fatalf("unequal fair comparison = %+v", result)
	}
	recordCells(t, rewirer, 500, "demo-memory-01", "demo-steer-left")
	if err := rewirer.AddLink("demo-memory-01", "demo-steer-left", 600); err != nil {
		t.Fatal(err)
	}
	if result := CompareFair(rewirer, grower); !result.Complete {
		t.Fatalf("matched fair comparison = %+v", result)
	}
}

func TestFairComparisonRequiresExperimentalControls(t *testing.T) {
	tests := []struct {
		name           string
		rewirerControl Control
		growerControl  Control
	}{
		{name: "random_controls", rewirerControl: ControlRandomLinks, growerControl: ControlRandomGrower},
		{name: "random_rewirer_experimental_grower", rewirerControl: ControlRandomLinks, growerControl: ControlExperimental},
		{name: "experimental_rewirer_random_grower", rewirerControl: ControlExperimental, growerControl: ControlRandomGrower},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rewirer, grower := matchedFairControlPair(t, test.rewirerControl, test.growerControl)
			result := CompareFair(rewirer, grower)
			if result.Complete || result.Reason != "fair comparison requires Rewirer and Grower arms" {
				t.Fatalf("fair control comparison = %+v", result)
			}
		})
	}

	rewirer, grower := matchedFairControlPair(t, ControlExperimental, ControlExperimental)
	if result := CompareFair(rewirer, grower); !result.Complete {
		t.Fatalf("matched experimental fair comparison = %+v", result)
	}
}

func TestAppetiteAblationLeavesGrowthAndPolicyInputsUntouched(t *testing.T) {
	normalConfig := fixtureConfig(ArmGrower)
	ablatedConfig := fixtureConfig(ArmGrower)
	ablatedConfig.AblateAppetite = true
	normal, err := NewEngine(normalConfig)
	if err != nil {
		t.Fatal(err)
	}
	ablated, err := NewEngine(ablatedConfig)
	if err != nil {
		t.Fatal(err)
	}
	for _, engine := range []*Engine{normal, ablated} {
		if err := engine.ApplyEvent(Event{TimeMS: 300, Generation: 4, Reward: true}); err != nil {
			t.Fatal(err)
		}
	}
	if !reflect.DeepEqual(normal.Totals(), ablated.Totals()) || !reflect.DeepEqual(normal.Audit(), ablated.Audit()) || !reflect.DeepEqual(normal.Neurons(), ablated.Neurons()) {
		t.Fatal("appetite ablation changed growth or neuron state")
	}
	normalLink, _ := normal.Link("demo-appetite-original")
	ablatedLink, _ := ablated.Link("demo-appetite-original")
	if normalLink.Disabled || !ablatedLink.Disabled || !ablatedLink.Ablated || ablatedLink.Removed || ablatedLink.Origin != OriginOriginal || ablatedLink.Strength != normalLink.Strength {
		t.Fatalf("appetite ablation links = normal %+v, ablated %+v", normalLink, ablatedLink)
	}
	if err := ablated.LearnLink("demo-appetite-original", 1); err == nil {
		t.Fatal("ablated appetite link remained learnable")
	}
}

func TestIncompleteRandomControlIsExplicit(t *testing.T) {
	experimental := newFixture(t, ArmRewirer)
	runRewardSchedule(t, experimental, 300, 600)
	randomConfig := fixtureConfig(ArmRewirer)
	randomConfig.Control = ControlRandomLinks
	random, err := NewEngine(randomConfig)
	if err != nil {
		t.Fatal(err)
	}
	if err := random.Reward(300); err != nil {
		t.Fatal(err)
	}
	if result := CompareRandomControl(experimental, random, false); result.Complete || !strings.Contains(result.Reason, "link totals differ") {
		t.Fatalf("incomplete random control = %+v", result)
	}
}

func TestRandomControlBudgetsStopAtMatchedAmounts(t *testing.T) {
	linkConfig := fixtureConfig(ArmRewirer)
	linkConfig.Control = ControlRandomLinks
	linkConfig.Budget = &Budget{Links: 2}
	links, err := NewEngine(linkConfig)
	if err != nil {
		t.Fatal(err)
	}
	runRewardSchedule(t, links, 300, 600, 900)
	if links.Totals().AddedLinks != 2 || links.Totals().AddedNeurons != 0 {
		t.Fatalf("random-link budget totals = %+v", links.Totals())
	}

	growerConfig := fixtureConfig(ArmGrower)
	growerConfig.Control = ControlRandomGrower
	growerConfig.Budget = &Budget{Links: 12, Neurons: 2}
	grower, err := NewEngine(growerConfig)
	if err != nil {
		t.Fatal(err)
	}
	runGrowerControlSchedule(t, grower)
	if err := grower.Reward(1500); err != nil {
		t.Fatal(err)
	}
	recordCells(t, grower, 1700, "demo-memory-01", "demo-steer-left")
	if err := grower.Reward(1800); err != nil {
		t.Fatal(err)
	}
	if grower.Totals().AddedLinks != 12 || grower.Totals().AddedNeurons != 2 {
		t.Fatalf("random-Grower budget totals = %+v", grower.Totals())
	}
}

func TestGrowthOffComparisonRequiresGrowthOffControl(t *testing.T) {
	engine, err := NewEngine(fixtureConfig(ArmLearner))
	if err != nil {
		t.Fatal(err)
	}
	if result := CompareGrowthOff(engine); result.Complete || !strings.Contains(result.Reason, "ControlGrowthOff") {
		t.Fatalf("zero-growth experimental Learner comparison = %+v", result)
	}
}

func TestRandomLinkComparisonRejectsMismatchedControl(t *testing.T) {
	experimental := newFixture(t, ArmRewirer)
	control := newFixture(t, ArmRewirer)
	runRewardSchedule(t, experimental, 300, 600, 900)
	runRewardSchedule(t, control, 300, 600, 900)
	if experimental.Totals().AddedLinks == 0 || control.Totals().AddedLinks != experimental.Totals().AddedLinks {
		t.Fatalf("mismatched-control fixture totals = %+v versus %+v", experimental.Totals(), control.Totals())
	}
	if result := CompareRandomControl(experimental, control, false); result.Complete || !strings.Contains(result.Reason, "pairing") {
		t.Fatalf("random-link mismatched-control comparison = %+v", result)
	}
}

func TestRandomGrowerComparisonRejectsMismatchedControl(t *testing.T) {
	experimental := newFixture(t, ArmGrower)
	control := newFixture(t, ArmGrower)
	runGrowerControlSchedule(t, experimental)
	runGrowerControlSchedule(t, control)
	if experimental.Totals().AddedLinks != control.Totals().AddedLinks || experimental.Totals().AddedNeurons != control.Totals().AddedNeurons {
		t.Fatalf("mismatched-control fixture totals = %+v versus %+v", experimental.Totals(), control.Totals())
	}
	if result := CompareRandomControl(experimental, control, true); result.Complete || !strings.Contains(result.Reason, "pairing") {
		t.Fatalf("random-Grower mismatched-control comparison = %+v", result)
	}
}

func TestRandomLinkComparisonRejectsMismatchedArms(t *testing.T) {
	experimental := newFixture(t, ArmRewirer)
	controlConfig := fixtureConfig(ArmGrower)
	controlConfig.Control = ControlRandomGrower
	controlConfig.Seed = 91
	control, err := NewEngine(controlConfig)
	if err != nil {
		t.Fatal(err)
	}
	runRewardSchedule(t, experimental, 300, 600, 900)
	runRewardSchedule(t, control, 300, 600, 900)
	if experimental.Totals().AddedLinks == 0 || control.Totals().AddedLinks != experimental.Totals().AddedLinks || experimental.Totals().AddedNeurons != 0 || control.Totals().AddedNeurons != 0 {
		t.Fatalf("mismatched-arm fixture totals = %+v versus %+v", experimental.Totals(), control.Totals())
	}
	if result := CompareRandomControl(experimental, control, false); result.Complete || !strings.Contains(result.Reason, "arms") {
		t.Fatalf("random-link mismatched-arm comparison = %+v", result)
	}
}

func TestRandomGrowerComparisonRejectsMismatchedArms(t *testing.T) {
	experimental := newFixture(t, ArmGrower)
	controlConfig := fixtureConfig(ArmRewirer)
	controlConfig.Control = ControlRandomLinks
	controlConfig.Seed = 92
	control, err := NewEngine(controlConfig)
	if err != nil {
		t.Fatal(err)
	}
	runRewardSchedule(t, experimental, 300, 600, 900)
	runRewardSchedule(t, control, 300, 600, 900)
	if experimental.Totals().AddedLinks == 0 || control.Totals().AddedLinks != experimental.Totals().AddedLinks || experimental.Totals().AddedNeurons != 0 || control.Totals().AddedNeurons != 0 {
		t.Fatalf("mismatched-arm fixture totals = %+v versus %+v", experimental.Totals(), control.Totals())
	}
	if result := CompareRandomControl(experimental, control, true); result.Complete || !strings.Contains(result.Reason, "arms") {
		t.Fatalf("random-Grower mismatched-arm comparison = %+v", result)
	}
}

func TestRandomGrowerComparisonRequiresNonzeroNeurons(t *testing.T) {
	experimental := newFixture(t, ArmGrower)
	controlConfig := fixtureConfig(ArmGrower)
	controlConfig.Control = ControlRandomGrower
	controlConfig.Seed = 88
	control, err := NewEngine(controlConfig)
	if err != nil {
		t.Fatal(err)
	}
	runRewardSchedule(t, experimental, 300, 600, 900)
	runRewardSchedule(t, control, 300, 600, 900)
	if experimental.Totals().AddedLinks == 0 || control.Totals().AddedLinks != experimental.Totals().AddedLinks || experimental.Totals().AddedNeurons != 0 || control.Totals().AddedNeurons != 0 {
		t.Fatalf("zero-neuron fixture totals = %+v versus %+v", experimental.Totals(), control.Totals())
	}
	if result := CompareRandomControl(experimental, control, true); result.Complete || !strings.Contains(result.Reason, "nonzero added neurons") {
		t.Fatalf("zero-neuron random-Grower comparison = %+v", result)
	}
}
