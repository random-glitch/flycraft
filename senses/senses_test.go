package senses

import (
	"math"
	"reflect"
	"testing"

	"github.com/Tnze/go-mc/level"
	"github.com/Tnze/go-mc/level/block"
	worldpkg "github.com/random-glitch/flycraft/world"
)

type testWorld struct {
	states   map[[3]int]int
	unloaded map[[2]int]bool
	revision uint64
}

func newTestWorld() *testWorld {
	return &testWorld{states: make(map[[3]int]int), unloaded: make(map[[2]int]bool)}
}

func (w *testWorld) State(x, y, z int) (int, bool) {
	if w.unloaded[[2]int{x >> 4, z >> 4}] {
		return 0, false
	}
	return w.states[[3]int{x, y, z}], true
}

func (w *testWorld) Revision() uint64 { return w.revision }

func (w *testWorld) set(x, y, z, state int) {
	w.states[[3]int{x, y, z}] = state
	w.revision++
}

func (w *testWorld) setUnloaded(x, z int, unloaded bool) {
	w.unloaded[[2]int{x, z}] = unloaded
	w.revision++
}

func blockState(t testing.TB, name string) int {
	t.Helper()
	for i, state := range block.StateList {
		if state.ID() == "minecraft:"+name {
			return i
		}
	}
	t.Fatalf("block %s is not in go-mc", name)
	return 0
}

func testInput() Input {
	return Input{Feet: [3]float64{0.5, 0, 0.5}, EyeHeight: 1.62, Yaw: 0}
}

func requireFiniteReading(t *testing.T, reading Reading) {
	t.Helper()
	for side, signals := range [][KindCount]Signal{reading.Left, reading.Right} {
		for kind, signal := range signals {
			for name, value := range map[string]float64{"sight": signal.Sight, "smell": signal.Smell, "looming": signal.Looming} {
				if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value >= 1 {
					t.Errorf("side %d kind %d %s = %v, want finite [0,1)", side, kind, name, value)
				}
			}
		}
	}
	for _, thing := range reading.Things {
		for _, value := range []float64{float64(thing.Distance), float64(thing.Angle), float64(thing.ClosingSpeed)} {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				t.Errorf("thing %+v has non-finite relative measurement", thing)
			}
		}
	}
}

func TestHiddenBehindWall(t *testing.T) {
	w := newTestWorld()
	w.set(0, 0, 5, blockState(t, "coal_ore"))
	w.set(0, 1, 2, blockState(t, "stone"))
	reading := New().Tick(w, testInput())
	for _, signals := range [][KindCount]Signal{reading.Left, reading.Right} {
		if signals[Coal].Smell <= 0 {
			t.Error("coal behind a wall must be smelled")
		}
		if signals[Coal].Sight != 0 {
			t.Errorf("coal behind a wall has sight %v, want 0", signals[Coal].Sight)
		}
	}
}

func TestDirectlyBehindIsSmelledNotSeen(t *testing.T) {
	w := newTestWorld()
	w.set(0, 0, -5, blockState(t, "coal_ore"))
	reading := New().Tick(w, testInput())
	if reading.Left[Coal].Smell == 0 || reading.Right[Coal].Smell == 0 {
		t.Fatal("something directly behind must be smelled on both sides")
	}
	if reading.Left[Coal].Sight != 0 || reading.Right[Coal].Sight != 0 {
		t.Error("something directly behind must not be seen")
	}
}

func TestLoomingCreeper(t *testing.T) {
	for _, test := range []struct {
		name      string
		positions [][3]float64
		want      float64
	}{
		{name: "walking in", positions: [][3]float64{{0, 0, 8}, {0, 0, 7}}, want: 1},
		{name: "standing still", positions: [][3]float64{{0, 0, 8}, {0, 0, 8}}, want: 0},
		{name: "walking away", positions: [][3]float64{{0, 0, 8}, {0, 0, 9}}, want: -1},
	} {
		t.Run(test.name, func(t *testing.T) {
			sensor := New()
			w := newTestWorld()
			var reading Reading
			for _, position := range test.positions {
				reading = sensor.Tick(w, Input{
					Feet: [3]float64{0, 0, 0}, EyeHeight: 1.62,
					Entities: []Entity{{ID: 1, Kind: "minecraft:creeper", Position: position}},
				})
			}
			got := reading.Left[Danger].Looming + reading.Right[Danger].Looming
			switch {
			case test.want > 0 && got <= 0:
				t.Errorf("approaching creeper looming = %v, want positive", got)
			case test.want == 0 && got != 0:
				t.Errorf("stationary creeper looming = %v, want 0", got)
			case test.want < 0 && got != 0:
				t.Errorf("retreating creeper looming = %v, want 0", got)
			}
			var creeper *Thing
			for i := range reading.Things {
				if reading.Things[i].Kind == Danger {
					creeper = &reading.Things[i]
				}
			}
			if creeper == nil {
				t.Fatal("creeper has no display row")
			}
			if test.want > 0 && creeper.ClosingSpeed <= 0 {
				t.Errorf("approaching creeper closing speed = %v", creeper.ClosingSpeed)
			}
			if test.want < 0 && creeper.ClosingSpeed >= 0 {
				t.Errorf("retreating creeper closing speed = %v", creeper.ClosingSpeed)
			}
		})
	}
}

func TestCreeperSightAndLoomingAtDistance(t *testing.T) {
	for _, distance := range []float64{16, 12, 9, 5, 3} {
		sensor := New()
		w := newTestWorld()
		input := func(z float64) Input {
			return Input{Feet: [3]float64{}, EyeHeight: 1.62, Yaw: 0, Entities: []Entity{{ID: 1, Kind: "minecraft:creeper", Position: [3]float64{0, 0, z}}}}
		}
		sensor.Tick(w, input(distance+1))
		reading := sensor.Tick(w, input(distance))
		left := reading.Left[Danger]
		right := reading.Right[Danger]
		t.Logf("creeper at %.0f blocks: sight L %.9f R %.9f; looming L %.9f R %.9f", distance, left.Sight, right.Sight, left.Looming, right.Looming)
		if left.Sight+right.Sight <= 0 {
			t.Errorf("creeper at %v blocks has no sight", distance)
		}
		if left.Looming+right.Looming <= 0 {
			t.Errorf("approaching creeper at %v blocks has no looming", distance)
		}
	}
}

func TestWalkingTowardStillCreeperLooms(t *testing.T) {
	sensor := New()
	w := newTestWorld()
	entity := Entity{ID: 1, Kind: "minecraft:creeper", Position: [3]float64{0, 0, 12}}
	in := Input{EyeHeight: 1.62, Entities: []Entity{entity}}
	sensor.Tick(w, in)
	in.Feet[2] = 1
	reading := sensor.Tick(w, in)
	if reading.Left[Danger].Looming+reading.Right[Danger].Looming <= 0 {
		t.Fatal("walking toward a still creeper must make it loom")
	}
}

func TestTwoThingsOnOppositeSides(t *testing.T) {
	left := Entity{ID: 1, Kind: "minecraft:cow", Position: [3]float64{2, 0, 5}}
	right := Entity{ID: 2, Kind: "minecraft:cow", Position: [3]float64{-2, 0, 5}}
	in := testInput()
	in.Feet = [3]float64{0, 0, 0}

	in.Entities = []Entity{left}
	onlyLeft := New().Tick(newTestWorld(), in)
	if onlyLeft.Left[Food].Smell <= onlyLeft.Right[Food].Smell {
		t.Error("a thing on the left must give the larger left signal")
	}
	in.Entities = []Entity{right}
	onlyRight := New().Tick(newTestWorld(), in)
	if onlyRight.Right[Food].Smell <= onlyRight.Left[Food].Smell {
		t.Error("a thing on the right must give the larger right signal")
	}
	in.Entities = []Entity{left, right}
	both := New().Tick(newTestWorld(), in)
	if both.Left[Food] != both.Right[Food] {
		t.Errorf("equal opposite things gave %+v and %+v", both.Left[Food], both.Right[Food])
	}
}

func TestUnloadedChunks(t *testing.T) {
	w := newTestWorld()
	coal := blockState(t, "coal_ore")
	w.set(0, 0, 5, coal)
	w.set(0, 0, 20, coal)
	w.setUnloaded(0, 0, true)
	reading := New().Tick(w, testInput())
	count := 0
	for _, thing := range reading.Things {
		if thing.Kind == Coal {
			count++
		}
	}
	if count != 1 {
		t.Errorf("sensed %d coal blocks, want only the loaded one", count)
	}
	if reading.Left[Coal].Smell <= 0 {
		t.Error("loaded coal beyond an unloaded column must still be smelled")
	}
	if reading.Left[Coal].Sight != 0 || reading.Right[Coal].Sight != 0 {
		t.Error("an unloaded column must occlude sight")
	}
	w.setUnloaded(0, 0, false)
	reading = New().Tick(w, testInput())
	if reading.Left[Coal].Sight <= 0 && reading.Right[Coal].Sight <= 0 {
		t.Error("coal is visible after the column loads")
	}
}

func TestStandingNextToThing(t *testing.T) {
	w := newTestWorld()
	w.set(1, 0, 0, blockState(t, "oak_log"))
	in := testInput()
	in.Feet = [3]float64{0, 0, 0}
	reading := New().Tick(w, in)
	if !reading.Left[Wood].Touch {
		t.Error("a log within 4.5 blocks of the eye must be touchable on its side")
	}
	if reading.Right[Wood].Touch {
		t.Error("a log distinctly on the left must not be touchable on the right")
	}

	in.Entities = []Entity{{ID: 9, Kind: "minecraft:cow", Position: [3]float64{0, 0, 2}}}
	reading = New().Tick(w, in)
	if !reading.Left[Food].Touch || !reading.Right[Food].Touch {
		t.Error("a creature dead ahead within 3 blocks must be touchable on both sides")
	}
}

func TestWorldTopAndBottom(t *testing.T) {
	w := worldpkg.New(-64)
	w.SetColumn(0, 0, level.EmptyChunk(24))
	stone := blockState(t, "stone")
	w.SetState(0, -64, 0, stone)
	w.SetState(0, 319, 0, stone)
	for _, y := range []float64{-64, 320} {
		reading := New().Tick(w, Input{Feet: [3]float64{0.5, y, 0.5}, EyeHeight: 1.62, Yaw: 0})
		requireFiniteReading(t, reading)
	}
}

func TestYawWellOutsideCompass(t *testing.T) {
	w := newTestWorld()
	w.set(2, 0, 5, blockState(t, "iron_ore"))
	in := testInput()
	in.Feet = [3]float64{0, 0, 0}
	in.Entities = []Entity{{ID: 1, Kind: "minecraft:cow", Position: [3]float64{-2, 0, 6}}}
	in.Yaw = 30 + 360*10000
	a := New().Tick(w, in)
	in.Yaw = 30 - 360*10000
	b := New().Tick(w, in)
	if !reflect.DeepEqual(a.Left, b.Left) || !reflect.DeepEqual(a.Right, b.Right) {
		t.Errorf("equivalent extreme yaws differ:\n%+v\n%+v", a, b)
	}
}

func TestManyThingsLevelOffBelowOne(t *testing.T) {
	oneWorld := newTestWorld()
	manyWorld := newTestWorld()
	coal := blockState(t, "coal_ore")
	oneWorld.set(0, 0, 5, coal)
	for z := 5; z < 25; z++ {
		manyWorld.set(0, 0, z, coal)
	}
	one := New().Tick(oneWorld, testInput())
	many := New().Tick(manyWorld, testInput())
	if many.Left[Coal].Smell <= one.Left[Coal].Smell {
		t.Error("many things must add to the signal")
	}
	requireFiniteReading(t, many)
}

func makeTreeWorld(t *testing.T, bases [][3]int) *testWorld {
	t.Helper()
	w := newTestWorld()
	log := blockState(t, "oak_log")
	leaves := blockState(t, "oak_leaves")
	for _, base := range bases {
		for y := range 5 {
			w.set(base[0], base[1]+y, base[2], log)
		}
		for dx := -2; dx <= 2; dx++ {
			for dz := -2; dz <= 2; dz++ {
				if dx == 0 && dz == 0 {
					continue
				}
				for y := 3; y <= 5; y++ {
					if dx*dx+dz*dz+(y-4)*(y-4) <= 5 {
						w.set(base[0]+dx, base[1]+y, base[2]+dz, leaves)
					}
				}
			}
		}
	}
	return w
}

func treeInput() Input {
	return Input{Feet: [3]float64{}, EyeHeight: 1.62, Yaw: 0}
}

func TestSaturatedTreeKeepsSmellDirection(t *testing.T) {
	reading := New().Tick(makeTreeWorld(t, [][3]int{{7, 0, 7}}), treeInput())
	left := reading.Left[Wood].Smell
	right := reading.Right[Wood].Smell
	t.Logf("one tree at 10 blocks, 45 degrees left: smell L %.6f R %.6f", left, right)
	if right <= 0 || left < 3*right {
		t.Fatalf("one tree gave smell L %v R %v, want left at least three times right", left, right)
	}
}

func TestManyTreesKeepSmellDirection(t *testing.T) {
	bases := [][3]int{{7, 0, 7}, {10, 0, 7}, {7, 0, 10}, {10, 0, 10}, {4, 0, 10}, {-8, 0, 7}}
	reading := New().Tick(makeTreeWorld(t, bases), treeInput())
	left := reading.Left[Wood].Smell
	right := reading.Right[Wood].Smell
	t.Logf("five trees left and one right: smell L %.6f R %.6f", left, right)
	if left <= 1.5*right {
		t.Fatalf("five trees left and one right gave L %v R %v", left, right)
	}
}

func TestStoneCliffKeepsSmellDirection(t *testing.T) {
	w := newTestWorld()
	stone := blockState(t, "stone")
	for x := 4; x <= 6; x++ {
		for y := -2; y <= 5; y++ {
			for z := -4; z <= 12; z++ {
				w.set(x, y, z, stone)
			}
		}
	}
	reading := New().Tick(w, treeInput())
	left := reading.Left[Stone].Smell
	right := reading.Right[Stone].Smell
	t.Logf("stone cliff on the left: smell L %.6f R %.6f", left, right)
	if left <= right {
		t.Fatalf("left cliff gave smell L %v R %v", left, right)
	}
}

func TestSignalRatiosSurviveTenTimesBlocks(t *testing.T) {
	var left, right accumulator
	left.addSight(0.11)
	left.addSmell(0.17)
	left.addLooming(0.07)
	right.addSight(0.03)
	right.addSmell(0.05)
	right.addLooming(0.02)
	var manyLeft, manyRight accumulator
	for range 10 {
		manyLeft.sight += left.sight
		manyLeft.smell += left.smell
		manyLeft.looming += left.looming
		manyRight.sight += right.sight
		manyRight.smell += right.smell
		manyRight.looming += right.looming
	}
	baseL, baseR := balancedSignals(left, right)
	manyL, manyR := balancedSignals(manyLeft, manyRight)
	for _, test := range []struct {
		name         string
		baseL, baseR float64
		manyL, manyR float64
	}{
		{"sight", baseL.Sight, baseR.Sight, manyL.Sight, manyR.Sight},
		{"smell", baseL.Smell, baseR.Smell, manyL.Smell, manyR.Smell},
		{"looming", baseL.Looming, baseR.Looming, manyL.Looming, manyR.Looming},
	} {
		baseRatio := test.baseL / test.baseR
		manyRatio := test.manyL / test.manyR
		t.Logf("10 times blocks %s ratio: %.9f -> %.9f", test.name, baseRatio, manyRatio)
		if math.Abs(manyRatio-baseRatio) > 1e-12*baseRatio {
			t.Errorf("%s ratio changed from %v to %v", test.name, baseRatio, manyRatio)
		}
	}
}

func TestBlockSmellRatioSurvivesTenTimesBlocks(t *testing.T) {
	in := treeInput()
	in.Feet[1] = -1.12
	stone := blockState(t, "stone")
	baseWorld := newTestWorld()
	baseWorld.set(7, 0, 7, stone)
	manyWorld := newTestWorld()
	for _, offset := range [][3]int{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}, {1, 1, 0}, {-1, -1, 0}, {1, 0, 1}, {-1, 0, -1}} {
		manyWorld.set(7+offset[0], offset[1], 7+offset[2], stone)
	}
	base := New().Tick(baseWorld, in)
	many := New().Tick(manyWorld, in)
	baseL := base.Left[Stone].Smell
	baseR := base.Right[Stone].Smell
	manyL := many.Left[Stone].Smell
	manyR := many.Right[Stone].Smell
	baseRatio := baseL / baseR
	manyRatio := manyL / manyR
	t.Logf("one block versus ten in the same direction: L %.6f R %.6f ratio %.9f -> L %.6f R %.6f ratio %.9f", baseL, baseR, baseRatio, manyL, manyR, manyRatio)
	if math.Abs(manyRatio-baseRatio) > 0.02*baseRatio {
		t.Fatalf("block ratio changed from %v to %v", baseRatio, manyRatio)
	}
	baseCount := 0
	manyCount := 0
	for _, thing := range base.Things {
		if thing.Kind == Stone {
			baseCount++
		}
	}
	for _, thing := range many.Things {
		if thing.Kind == Stone {
			manyCount++
		}
	}
	if baseCount != 1 || manyCount != 10 {
		t.Fatalf("sensed %d and %d stone blocks, want 1 and 10", baseCount, manyCount)
	}
}

func TestNearerTreeSmellsStronger(t *testing.T) {
	near := New().Tick(makeTreeWorld(t, [][3]int{{3, 0, 3}}), treeInput())
	far := New().Tick(makeTreeWorld(t, [][3]int{{7, 0, 7}}), treeInput())
	nearTotal := near.Left[Wood].Smell + near.Right[Wood].Smell
	farTotal := far.Left[Wood].Smell + far.Right[Wood].Smell
	t.Logf("tree smell totals: near %.6f (L %.6f R %.6f), far %.6f (L %.6f R %.6f)", nearTotal, near.Left[Wood].Smell, near.Right[Wood].Smell, farTotal, far.Left[Wood].Smell, far.Right[Wood].Smell)
	if nearTotal <= farTotal {
		t.Fatalf("near tree smell %v did not exceed far tree smell %v", nearTotal, farTotal)
	}
}

func TestSideBalanceMovesSmoothly(t *testing.T) {
	previous := 0.0
	for i := -20; i <= 20; i++ {
		x := float64(i) * 0.2
		in := testInput()
		in.Feet = [3]float64{0, 0, 0}
		in.Entities = []Entity{{ID: 1, Kind: "minecraft:cow", Position: [3]float64{x, 0, 6}}}
		reading := New().Tick(newTestWorld(), in)
		balance := reading.Left[Food].Smell - reading.Right[Food].Smell
		if i > -20 && math.Abs(balance-previous) > 0.03 {
			t.Fatalf("balance jumped from %v to %v at x %v", previous, balance, x)
		}
		if i == 0 && reading.Left[Food] != reading.Right[Food] {
			t.Error("something dead ahead must count equally on both sides")
		}
		previous = balance
	}
}
