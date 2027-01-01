package body

import "math"

const (
	bodyHalfWidth = 0.3
	bodyHeight    = 1.8
	stepHeight    = 0.6
	moveEPS       = 1e-7
)

type solidBox struct {
	min, max [3]float64
}

// solidIter walks the blocks in the same expanded region as the reference
// simulation, without building a slice of solids for every sweep.
type solidIter struct {
	world   World
	x0, x1  int
	y0, y1  int
	z0, z1  int
	x, y, z int
	block   Block
	box     int
}

func (it *solidIter) init(w World, b [6]float64) {
	it.world = w
	it.x0 = int(math.Floor(b[0])) - 1
	it.x1 = int(math.Floor(b[3])) + 1
	it.y0 = int(math.Floor(b[1])) - 2
	it.y1 = int(math.Floor(b[4])) + 1
	it.z0 = int(math.Floor(b[2])) - 1
	it.z1 = int(math.Floor(b[5])) + 1
	it.x, it.y, it.z = it.x0, it.y0, it.z0
	it.box = 0
}

func (it *solidIter) next() (solidBox, bool) {
	for it.x <= it.x1 {
		for it.y <= it.y1 {
			for it.z <= it.z1 {
				if it.box == 0 {
					it.block = it.world.At(it.x, it.y, it.z)
				}
				for it.box < len(it.block.Boxes) {
					k := it.block.Boxes[it.box]
					it.box++
					return solidBox{
						min: [3]float64{float64(it.x) + k.Min[0], float64(it.y) + k.Min[1], float64(it.z) + k.Min[2]},
						max: [3]float64{float64(it.x) + k.Max[0], float64(it.y) + k.Max[1], float64(it.z) + k.Max[2]},
					}, true
				}
				it.box = 0
				it.z++
			}
			it.z = it.z0
			it.y++
		}
		it.y = it.y0
		it.x++
	}
	return solidBox{}, false
}

func playerBox(p [3]float64) [6]float64 {
	return [6]float64{
		p[0] - bodyHalfWidth, p[1], p[2] - bodyHalfWidth,
		p[0] + bodyHalfWidth, p[1] + bodyHeight, p[2] + bodyHalfWidth,
	}
}

func growBox(b [6]float64, movement [3]float64) [6]float64 {
	var out [6]float64
	for i := range 3 {
		out[i] = b[i]
		out[i+3] = b[i+3]
		if movement[i] < 0 {
			out[i] += movement[i]
		} else if movement[i] > 0 {
			out[i+3] += movement[i]
		}
	}
	return out
}

func touches(near [6]float64, k solidBox) bool {
	for i := range 3 {
		if !(near[i+3] > k.min[i] && near[i] < k.max[i]) {
			return false
		}
	}
	return true
}

func boxHitsSolid(w World, b [6]float64) bool {
	var solids solidIter
	solids.init(w, b)
	for {
		k, ok := solids.next()
		if !ok {
			return false
		}
		overlap := true
		for i := range 3 {
			if !(b[i+3] > k.min[i]+moveEPS && b[i] < k.max[i]-moveEPS) {
				overlap = false
				break
			}
		}
		if overlap {
			return true
		}
	}
}

// sweep moves Y, then the larger horizontal axis, then the other axis. The
// expanded box is the region from which all candidate solids are drawn.
func (m *Mover) sweep(w World, b [6]float64, movement [3]float64, expanded [6]float64) [3]float64 {
	var out [3]float64
	axes := [3]int{1, 2, 0}
	if math.Abs(movement[0]) >= math.Abs(movement[2]) {
		axes = [3]int{1, 0, 2}
	}
	var solids solidIter
	for _, axis := range axes {
		d := movement[axis]
		solids.init(w, expanded)
		for {
			k, ok := solids.next()
			if !ok {
				break
			}
			if math.Abs(d) < moveEPS {
				d = 0
				break
			}
			separated := false
			for i := range 3 {
				if i == axis {
					continue
				}
				if b[i+3]-moveEPS <= k.min[i] || b[i]+moveEPS >= k.max[i] {
					separated = true
					break
				}
			}
			if separated {
				continue
			}
			if d > 0 && k.min[axis]-b[axis+3] >= -moveEPS {
				if candidate := k.min[axis] - b[axis+3]; candidate < d {
					d = candidate
				}
			} else if d < 0 && k.max[axis]-b[axis] <= moveEPS {
				if candidate := k.max[axis] - b[axis]; candidate > d {
					d = candidate
				}
			}
		}
		if math.Abs(d) < moveEPS {
			d = 0
		}
		out[axis] = d
		b[axis] += d
		b[axis+3] += d
	}
	return out
}

func (m *Mover) tryStep(w World, original, base, near [6]float64, movement, got [3]float64, f float64) ([3]float64, bool) {
	if f < 0 || f == got[1] || f > stepHeight {
		return [3]float64{}, false
	}
	up := m.sweep(w, base, [3]float64{movement[0], f, movement[2]}, near)
	if up[0]*up[0]+up[2]*up[2] > got[0]*got[0]+got[2]*got[2] {
		return [3]float64{up[0], up[1] + base[1] - original[1], up[2]}, true
	}
	return [3]float64{}, false
}

func (m *Mover) collide(w World, movement [3]float64) [3]float64 {
	original := playerBox(m.Pos)
	got := m.sweep(w, original, movement, growBox(original, movement))
	landed := got[1] != movement[1] && movement[1] < 0
	if !(landed || m.OnGround) || (got[0] == movement[0] && got[2] == movement[2]) {
		return got
	}

	base := original
	if landed {
		base[1] += got[1]
		base[4] += got[1]
	}
	near := growBox(base, [3]float64{movement[0], stepHeight, movement[2]})
	if !landed {
		near[1] -= 1e-5
	}

	var solids solidIter
	// Select the next edge by scanning again, lowest first.
	last := 0.0
	haveLast := false
	for {
		next := math.Inf(1)
		found := false
		solids.init(w, near)
		for {
			k, ok := solids.next()
			if !ok {
				break
			}
			if !touches(near, k) {
				continue
			}
			for _, edge := range [2]float64{k.min[1], k.max[1]} {
				f := edge - base[1]
				if math.IsNaN(f) || f < 0 || f == got[1] || f > stepHeight {
					continue
				}
				if haveLast && f <= last {
					continue
				}
				if !found || f < next {
					next, found = f, true
				}
			}
		}
		if !found {
			break
		}
		if result, ok := m.tryStep(w, original, base, near, movement, got, next); ok {
			return result
		}
		last, haveLast = next, true
	}
	return got
}

func (m *Mover) move(w World) {
	movement := m.Vel
	got := m.collide(w, movement)
	if got[0]*got[0]+got[1]*got[1]+got[2]*got[2] > 1e-7 {
		for i := range 3 {
			m.Pos[i] += got[i]
		}
	}
	cx := math.Abs(got[0]-movement[0]) >= 1e-5
	cz := math.Abs(got[2]-movement[2]) >= 1e-5
	m.HitWall = cx || cz
	m.OnGround = got[1] != movement[1] && movement[1] < 0
	if cx {
		m.Vel[0] = 0
	}
	if cz {
		m.Vel[2] = 0
	}
	if got[1] != movement[1] {
		m.Vel[1] = 0
	}
}

func (m *Mover) depth(w World, b [6]float64) float64 {
	b[0] += 0.001
	b[1] += 0.001
	b[2] += 0.001
	b[3] -= 0.001
	b[4] -= 0.001
	b[5] -= 0.001
	depth := 0.0
	x0, x1 := int(math.Floor(b[0])), int(math.Ceil(b[3]))
	y0, y1 := int(math.Floor(b[1])), int(math.Ceil(b[4]))
	z0, z1 := int(math.Floor(b[2])), int(math.Ceil(b[5]))
	for x := x0; x < x1; x++ {
		for y := y0; y < y1; y++ {
			for z := z0; z < z1; z++ {
				h := w.At(x, y, z).Water
				if h != 0 && w.At(x, y+1, z).Water != 0 {
					h = 1
				}
				if h != 0 && float64(y)+h >= b[1] {
					if d := float64(y) + h - b[1]; d > depth {
						depth = d
					}
				}
			}
		}
	}
	return depth
}

func (m *Mover) push(forward, left, speed, yaw float64) {
	n := forward*forward + left*left
	if n < 1e-7 {
		return
	}
	if n > 1 {
		n = math.Sqrt(n)
		forward /= n
		left /= n
	}
	angle := yaw * (math.Pi / 180)
	sine, cosine := math.Sin(angle), math.Cos(angle)
	m.Vel[0] += (left*cosine - forward*sine) * speed
	m.Vel[2] += (forward*cosine + left*sine) * speed
}

func (m *Mover) leap(sprint bool, yaw float64) {
	if m.Vel[1] < 0.42 {
		m.Vel[1] = 0.42
	}
	if sprint {
		angle := yaw * (math.Pi / 180)
		m.Vel[0] -= math.Sin(angle) * 0.2
		m.Vel[2] += math.Cos(angle) * 0.2
	}
	m.jumpDelay = 10
}
