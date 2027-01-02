package senses

import (
	"math"
	"testing"
	"time"

	"github.com/Tnze/go-mc/level"
	worldpkg "github.com/random-glitch/flycraft/world"
)

var benchmarkReading Reading

func buildBenchmarkWorld(t testing.TB) *denseWorld {
	t.Helper()
	w := newDenseWorld()
	grass := blockState(t, "grass_block")
	dirt := blockState(t, "dirt")
	stone := blockState(t, "stone")
	log := blockState(t, "oak_log")
	leaves := blockState(t, "oak_leaves")
	ores := []int{blockState(t, "coal_ore"), blockState(t, "iron_ore"), blockState(t, "diamond_ore")}
	set := func(x, y, z, state int) {
		if index, ok := denseIndex(x, y, z); ok {
			w.states[index] = state
		}
	}
	for x := -47; x < 47; x++ {
		for z := -47; z < 47; z++ {
			set(x, -1, z, grass)
			set(x, -2, z, dirt)
			for y := -12; y <= -3; y++ {
				state := stone
				if (x*31+z*17+y*13)&31 == 0 {
					state = ores[((x+z-y)%3+3)%3]
				}
				set(x, y, z, state)
			}
		}
	}
	for x := -40; x <= 40; x += 13 {
		for z := -40; z <= 40; z += 13 {
			for y := 0; y < 4; y++ {
				set(x, y, z, log)
			}
			for dx := -2; dx <= 2; dx++ {
				for dz := -2; dz <= 2; dz++ {
					for y := 3; y <= 5; y++ {
						if dx*dx+dz*dz+(y-4)*(y-4) <= 5 {
							set(x+dx, y, z+dz, leaves)
						}
					}
				}
			}
		}
	}
	w.revision++
	return w
}

func BenchmarkTick(b *testing.B) {
	w := buildBenchmarkWorld(b)
	sensor := New()
	angle := 0.0
	in := Input{Feet: [3]float64{10, 0, 0}, EyeHeight: 1.62, Yaw: 0}
	for i := 0; i < 120; i++ {
		angle += 0.07
		in.Feet[0] = 10 * math.Cos(angle)
		in.Feet[2] = 10 * math.Sin(angle)
		in.Yaw = angle * 180 / math.Pi
		benchmarkReading = sensor.Tick(w, in)
	}
	total := time.Duration(0)
	worst := time.Duration(0)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		angle += 0.07
		in.Feet[0] = 10 * math.Cos(angle)
		in.Feet[2] = 10 * math.Sin(angle)
		in.Yaw = angle * 180 / math.Pi
		if i%37 == 0 {
			x := int(math.Floor(in.Feet[0])) + 3
			z := int(math.Floor(in.Feet[2])) - 2
			state := 0
			if i%74 == 0 {
				state = blockState(b, "grass_block")
			}
			w.set(x, 0, z, state)
		}
		start := time.Now()
		benchmarkReading = sensor.Tick(w, in)
		elapsed := time.Since(start)
		total += elapsed
		if elapsed > worst {
			worst = elapsed
		}
	}
	b.StopTimer()
	averageMS := float64(total) / float64(b.N) / float64(time.Millisecond)
	worstMS := float64(worst) / float64(time.Millisecond)
	b.ReportMetric(averageMS, "avg_ms")
	b.ReportMetric(worstMS, "worst_ms")
	b.ReportMetric(float64(len(benchmarkReading.Things)), "things")
	b.ReportMetric(float64(len(sensor.cache.blocks)), "scanned_blocks")
	b.Logf("things %d scanned blocks %d", len(benchmarkReading.Things), len(sensor.cache.blocks))
	if b.N >= 100 && (averageMS >= 1 || worstMS >= 5) {
		b.Errorf("tick speed average %.3f ms, worst %.3f ms; want average < 1 ms and worst < 5 ms", averageMS, worstMS)
	}
}

type benchmarkBlockStates struct {
	grass, dirt, stone  int
	log, leaves         int
	coal, iron, diamond int
}

type realBenchmarkWorld struct {
	world    *worldpkg.World
	blocks   benchmarkBlockStates
	edits    [][3]int
	arrivals [][2]int
}

func newRealBenchmarkWorld(t testing.TB) *realBenchmarkWorld {
	w := &realBenchmarkWorld{
		world: worldpkg.New(-64),
		blocks: benchmarkBlockStates{
			grass: blockState(t, "grass_block"), dirt: blockState(t, "dirt"),
			stone: blockState(t, "stone"), log: blockState(t, "oak_log"),
			leaves: blockState(t, "oak_leaves"), coal: blockState(t, "coal_ore"),
			iron: blockState(t, "iron_ore"), diamond: blockState(t, "diamond_ore"),
		},
	}
	for x := -4; x <= 4; x++ {
		for z := -4; z <= 4; z++ {
			w.world.SetColumn(x, z, w.column(x, z))
		}
	}
	for x := -60; x <= 72; x += 12 {
		for z := -60; z <= 72; z += 12 {
			w.edits = append(w.edits, [3]int{x, 0, z})
		}
	}
	w.arrivals = [][2]int{{-4, -4}, {4, 4}, {0, 4}, {-4, 0}, {4, 0}, {0, -4}, {2, 2}, {-2, -2}, {0, 0}}
	return w
}

func (w *realBenchmarkWorld) column(chunkX, chunkZ int) *level.Chunk {
	c := level.EmptyChunk(24)
	set := func(x, y, z, state int) {
		if x>>4 != chunkX || z>>4 != chunkZ || y < -64 || y >= 320 {
			return
		}
		relativeY := y + 64
		index := (relativeY&15)<<8 | (z&15)<<4 | (x & 15)
		c.Sections[relativeY>>4].SetBlock(index, level.BlocksState(state))
	}
	ores := []int{w.blocks.coal, w.blocks.iron, w.blocks.diamond}
	for x := chunkX * 16; x < chunkX*16+16; x++ {
		for z := chunkZ * 16; z < chunkZ*16+16; z++ {
			for y := -12; y <= -3; y++ {
				state := w.blocks.stone
				if (x*31+z*17+y*13)&31 == 0 {
					state = ores[((x+z-y)%3+3)%3]
				}
				set(x, y, z, state)
			}
			set(x, -2, z, w.blocks.dirt)
			set(x, -1, z, w.blocks.grass)
		}
	}
	for treeX := -40; treeX <= 40; treeX += 13 {
		for treeZ := -40; treeZ <= 40; treeZ += 13 {
			for y := range 4 {
				set(treeX, y, treeZ, w.blocks.log)
			}
			for dx := -2; dx <= 2; dx++ {
				for dz := -2; dz <= 2; dz++ {
					if dx == 0 && dz == 0 {
						continue
					}
					for y := 3; y <= 5; y++ {
						if dx*dx+dz*dz+(y-4)*(y-4) <= 5 {
							set(treeX+dx, y, treeZ+dz, w.blocks.leaves)
						}
					}
				}
			}
		}
	}
	return c
}

func BenchmarkRealWorldTick(b *testing.B) {
	w := newRealBenchmarkWorld(b)
	sensor := New()
	angle := 0.0
	in := Input{Feet: [3]float64{10, 0, 0}, EyeHeight: 1.62, Yaw: 0, Entities: []Entity{
		{ID: 1, Kind: "minecraft:zombie"},
		{ID: 2, Kind: "minecraft:cow"},
		{ID: 3, Kind: "minecraft:creeper"},
	}}
	step := 0
	advance := func() {
		angle += 0.025
		in.Feet[0] = 10 * math.Cos(angle)
		in.Feet[2] = 10 * math.Sin(angle)
		in.Yaw = angle * 180 / math.Pi
		in.Entities[0].Position = [3]float64{in.Feet[0] + 2, in.Feet[1], in.Feet[2] + 5}
		in.Entities[1].Position = [3]float64{in.Feet[0] - 3, in.Feet[1], in.Feet[2] + 4}
		in.Entities[2].Position = [3]float64{in.Feet[0] + 1, in.Feet[1], in.Feet[2] - 4}
		if step%7 == 0 {
			edit := w.edits[(step/7)%len(w.edits)]
			state := 0
			if (step/7)%2 == 0 {
				state = w.blocks.coal
			}
			w.world.SetState(edit[0], edit[1], edit[2], state)
		}
		if step%20 == 0 {
			arrival := w.arrivals[(step/20)%len(w.arrivals)]
			w.world.SetColumn(arrival[0], arrival[1], w.column(arrival[0], arrival[1]))
		}
		step++
	}
	for range 120 {
		advance()
		benchmarkReading = sensor.Tick(w.world, in)
	}
	initialFullScans := sensor.cache.fullScans
	total := time.Duration(0)
	worst := time.Duration(0)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		advance()
		start := time.Now()
		benchmarkReading = sensor.Tick(w.world, in)
		elapsed := time.Since(start)
		total += elapsed
		if elapsed > worst {
			worst = elapsed
		}
	}
	b.StopTimer()
	averageMS := float64(total) / float64(b.N) / float64(time.Millisecond)
	worstMS := float64(worst) / float64(time.Millisecond)
	fullScans := sensor.cache.fullScans - initialFullScans
	b.ReportMetric(averageMS, "avg_ms")
	b.ReportMetric(worstMS, "worst_ms")
	b.ReportMetric(float64(len(benchmarkReading.Things)), "things")
	b.ReportMetric(float64(len(sensor.cache.blocks)), "scanned_blocks")
	b.ReportMetric(float64(fullScans), "full_scans")
	b.Logf("real world things %d scanned blocks %d full scans %d", len(benchmarkReading.Things), len(sensor.cache.blocks), fullScans)
	if b.N >= 100 && fullScans != 0 {
		b.Errorf("real-world tick caused %d full scans", fullScans)
	}
	if b.N >= 100 && (averageMS >= 1 || worstMS >= 5) {
		b.Errorf("real-world tick speed average %.3f ms, worst %.3f ms; want average < 1 ms and worst < 5 ms", averageMS, worstMS)
	}
}
