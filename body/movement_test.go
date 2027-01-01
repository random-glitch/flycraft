package body

import (
	"encoding/json"
	"math"
	"math/rand/v2"
	"os"
	"testing"
)

type grid map[[3]int]Block

func (g grid) At(x, y, z int) Block { return g[[3]int{x, y, z}] }

type moveCase struct {
	Start  [3]float64
	Blocks [][4]any
	Inputs []struct {
		Ticks          int
		Fwd, Left, Yaw float64
		Jump, Sprint   bool
	}
	Path [][7]float64
}

func loadCases(t testing.TB) (map[string]Block, map[string]moveCase) {
	raw, err := os.ReadFile("testdata/movement.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Kinds map[string]struct {
			Boxes           [][6]float64
			Friction, Water float64
		}
		Cases map[string]moveCase
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	kinds := map[string]Block{}
	for name, k := range f.Kinds {
		b := Block{Friction: k.Friction, Water: k.Water}
		for _, x := range k.Boxes {
			b.Boxes = append(b.Boxes, Box{[3]float64{x[0], x[1], x[2]}, [3]float64{x[3], x[4], x[5]}})
		}
		kinds[name] = b
	}
	return kinds, f.Cases
}

func (c moveCase) world(kinds map[string]Block) grid {
	g := grid{}
	for _, b := range c.Blocks {
		g[[3]int{int(b[0].(float64)), int(b[1].(float64)), int(b[2].(float64))}] = kinds[b[3].(string)]
	}
	return g
}

// Every tick of every recorded path: position, velocity and whether it stands on something.
func TestRecordedPaths(t *testing.T) {
	kinds, cases := loadCases(t)
	if len(cases) != 15 {
		t.Fatalf("%d cases, want 15", len(cases))
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			w, m, tick := c.world(kinds), Mover{Pos: c.Start}, 0
			for _, in := range c.Inputs {
				for range in.Ticks {
					m.Tick(w, Input{in.Fwd, in.Left, in.Jump, in.Sprint, in.Yaw})
					want := c.Path[tick]
					got := [7]float64{m.Pos[0], m.Pos[1], m.Pos[2], m.Vel[0], m.Vel[1], m.Vel[2]}
					if m.OnGround {
						got[6] = 1
					}
					for i := range got {
						if !(math.Abs(got[i]-want[i]) < 1e-6) {
							t.Fatalf("tick %d:\n got %v\nwant %v", tick, got, want)
						}
					}
					tick++
				}
			}
			if tick != len(c.Path) {
				t.Fatalf("ran %d ticks, recorded %d", tick, len(c.Path))
			}
			if name == "wall" && !m.HitWall || name == "walk" && m.HitWall {
				t.Errorf("HitWall is %v", m.HitWall)
			}
		})
	}
}

// Random keys in random rubble: it must never end up inside a block or fall through the floor.
func TestNeverInsideABlock(t *testing.T) {
	kinds, _ := loadCases(t)
	solid := []string{"stone", "slab", "stairs", "fence", "ice", "water"}
	for seed := range uint64(40) {
		r := rand.New(rand.NewPCG(seed, 7))
		w := grid{}
		for x := -12; x <= 12; x++ {
			for z := -12; z <= 12; z++ {
				w[[3]int{x, 0, z}] = kinds["stone"]
				for y := 1; y <= 5; y++ {
					edge := x == -12 || x == 12 || z == -12 || z == 12
					if edge {
						w[[3]int{x, y, z}] = kinds["stone"]
					} else if y < 4 && (x != 0 || z != 0) && r.IntN(5) == 0 {
						w[[3]int{x, y, z}] = kinds[solid[r.IntN(len(solid))]]
					}
				}
			}
		}
		for x := -12; x <= 12; x++ { // lid, so it cannot climb out
			for z := -12; z <= 12; z++ {
				w[[3]int{x, 6, z}] = kinds["stone"]
			}
		}
		m := Mover{Pos: [3]float64{0.5, 1, 0.5}}
		for tick := range 1500 {
			in := Input{float64(r.IntN(3) - 1), float64(r.IntN(3) - 1), r.IntN(2) == 0, r.IntN(2) == 0, r.Float64() * 360}
			m.Tick(w, in)
			if b, in := inside(w, m.Pos); in {
				t.Fatalf("seed %d tick %d: at %v, inside the block at %v", seed, tick, m.Pos, b)
			}
			if !(m.Pos[1] > 0.999) {
				t.Fatalf("seed %d tick %d: fell to %v", seed, tick, m.Pos)
			}
		}
	}
}

func inside(w grid, p [3]float64) ([3]int, bool) {
	const e = 1e-5
	lo := [3]float64{p[0] - 0.3 + e, p[1] + e, p[2] - 0.3 + e}
	hi := [3]float64{p[0] + 0.3 - e, p[1] + 1.8 - e, p[2] + 0.3 - e}
	for at, b := range w {
		for _, x := range b.Boxes {
			hit := true
			for i := range 3 {
				hit = hit && hi[i] > float64(at[i])+x.Min[i] && lo[i] < float64(at[i])+x.Max[i]
			}
			if hit {
				return at, true
			}
		}
	}
	return [3]int{}, false
}

// Every fly moves every tick, and the practice world will run thousands of ticks a second.
func TestNoGarbage(t *testing.T) {
	kinds, cases := loadCases(t)
	w, m := cases["stairs"].world(kinds), Mover{Pos: cases["stairs"].Start}
	if n := testing.AllocsPerRun(200, func() { m.Tick(w, Input{Forward: 1, Jump: true}) }); n > 0 {
		t.Errorf("%v allocations per tick, want 0", n)
	}
}
