package senses

import (
	"math"
	"reflect"

	"github.com/Tnze/go-mc/level/block"
	worldpkg "github.com/random-glitch/flycraft/world"
)

const (
	smellRange       = 24.0
	sightRange       = 8.0
	entitySightRange = 24.0
	blockReach       = 4.5
	creatureReach    = 3.0
	cacheMargin      = 2.0
	cacheRadius      = 27.0
	fullScanRadius   = 26.0
	deepDropRange    = 6
	deepDropMinimum  = 4
	deepDropScan     = 8
	fixedScale       = 1e9
	maxCachedCells   = 262144
)

type changeWorld interface {
	RevisionedWorld
	Changes(since uint64, dst []worldpkg.Change) (uint64, []worldpkg.Change, bool)
}

type stateInfo struct {
	mask  kindMask
	solid bool
}

var stateTable = buildStateTable()

func buildStateTable() []stateInfo {
	table := make([]stateInfo, len(block.StateList))
	for i, state := range block.StateList {
		table[i].mask = blockKinds[state.ID()]
		table[i].solid = len(worldpkg.BlockOf(i).Boxes) != 0
	}
	return table
}

func infoForState(state int) stateInfo {
	if state <= 0 || state >= len(stateTable) {
		return stateInfo{}
	}
	return stateTable[state]
}

type cachedBlock struct {
	position [3]int32
	mask     kindMask
}

type cellState uint8

const (
	cellSolid cellState = iota + 1
	cellUnloaded
)

type blockCache struct {
	world         World
	center        [3]float64
	radius        float64
	radiusSquared float64
	revision      uint64
	valid         bool
	blocks        []cachedBlock
	cells         map[[3]int32]cellState
	changeBuffer  []worldpkg.Change
	fullScans     int
}

func (c *blockCache) reset(w World, eye [3]float64, radius float64, revision uint64, valid bool) {
	c.world = w
	c.center = eye
	c.radius = radius
	c.radiusSquared = radius * radius
	c.revision = revision
	c.valid = valid
	c.blocks = c.blocks[:0]
	if c.cells == nil {
		c.cells = make(map[[3]int32]cellState)
	} else {
		clear(c.cells)
	}
}

func sameWorld(a, b World) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	typeA := reflect.TypeOf(a)
	return typeA == reflect.TypeOf(b) && typeA.Comparable() && a == b
}

func (s *Sensor) fullCacheScan(w World, eye [3]float64, radius float64, revision uint64, valid bool) {
	s.cache.fullScans++
	s.cache.reset(w, eye, radius, revision, valid)
	s.scanRegion(w, eye, radius, eye, 0, false)
}

func (s *Sensor) prepareBlocks(w World, eye [3]float64) {
	revisioned, versioned := w.(RevisionedWorld)
	if !versioned {
		s.fullCacheScan(w, eye, fullScanRadius, 0, false)
		return
	}
	changing, hasChanges := w.(changeWorld)
	same := s.cache.valid && sameWorld(s.cache.world, w)
	revision := revisioned.Revision()
	if hasChanges && same {
		var changes []worldpkg.Change
		var complete bool
		revision, changes, complete = changing.Changes(s.cache.revision, s.cache.changeBuffer[:0])
		s.cache.changeBuffer = changes
		if complete {
			moved := distance(s.cache.center, eye) > cacheMargin
			if moved && len(s.cache.cells) > maxCachedCells {
				s.fullCacheScan(w, eye, cacheRadius, revision, true)
				return
			}
			for _, change := range changes {
				if !s.applyChange(w, change) {
					s.fullCacheScan(w, eye, cacheRadius, revision, true)
					return
				}
			}
			if moved {
				s.recenter(w, eye, revision)
			} else {
				s.cache.revision = revision
			}
			return
		}
	}
	if same && !hasChanges && s.cache.revision == revision {
		if distance(s.cache.center, eye) <= cacheMargin {
			return
		}
		if len(s.cache.cells) <= maxCachedCells {
			s.recenter(w, eye, revision)
			return
		}
	}
	s.fullCacheScan(w, eye, cacheRadius, revision, true)
}

func (s *Sensor) recenter(w World, eye [3]float64, revision uint64) {
	oldCenter := s.cache.center
	oldRadius := s.cache.radius
	blocks := s.cache.blocks[:0]
	for _, cached := range s.cache.blocks {
		if insideSphere(cached.position, eye, cacheRadius) {
			blocks = append(blocks, cached)
		}
	}
	s.cache.blocks = blocks
	for position := range s.cache.cells {
		if !insideSphere(position, eye, cacheRadius) {
			delete(s.cache.cells, position)
		}
	}
	s.cache.world = w
	s.cache.center = eye
	s.cache.radius = cacheRadius
	s.cache.radiusSquared = cacheRadius * cacheRadius
	s.cache.revision = revision
	s.cache.valid = true
	s.scanRegion(w, eye, cacheRadius, oldCenter, oldRadius, true)
}

func (s *Sensor) applyChange(w World, change worldpkg.Change) bool {
	switch change.Kind {
	case worldpkg.ChangeBlock:
		position := [3]int32{int32(change.X), int32(change.Y), int32(change.Z)}
		if !s.cache.contains(position) {
			return true
		}
		info := infoForState(change.State)
		delete(s.cache.cells, position)
		if info.solid {
			s.cache.cells[position] = cellSolid
		}
		index := -1
		for i, cached := range s.cache.blocks {
			if cached.position == position {
				index = i
				break
			}
		}
		if info.mask == 0 {
			if index >= 0 {
				last := len(s.cache.blocks) - 1
				s.cache.blocks[index] = s.cache.blocks[last]
				s.cache.blocks = s.cache.blocks[:last]
			}
		} else if index >= 0 {
			s.cache.blocks[index].mask = info.mask
		} else {
			s.cache.blocks = append(s.cache.blocks, cachedBlock{position: position, mask: info.mask})
		}
		return true
	case worldpkg.ChangeColumn:
		if !s.cache.columnIntersects(change.X, change.Z) {
			return true
		}
		s.scanColumn(w, change.X, change.Z)
		return true
	default:
		return false
	}
}

func (c *blockCache) columnIntersects(chunkX, chunkZ int) bool {
	minX := float64(chunkX * 16)
	minZ := float64(chunkZ * 16)
	nearestX := math.Max(minX, math.Min(c.center[0], minX+16))
	nearestZ := math.Max(minZ, math.Min(c.center[2], minZ+16))
	dx := nearestX - c.center[0]
	dz := nearestZ - c.center[2]
	return dx*dx+dz*dz <= c.radiusSquared
}

func (s *Sensor) scanColumn(w World, chunkX, chunkZ int) {
	blocks := s.cache.blocks[:0]
	for _, cached := range s.cache.blocks {
		if cached.position[0]>>4 == int32(chunkX) && cached.position[2]>>4 == int32(chunkZ) {
			continue
		}
		blocks = append(blocks, cached)
	}
	s.cache.blocks = blocks
	center := s.cache.center
	baseX := chunkX * 16
	baseZ := chunkZ * 16
	for x := baseX; x < baseX+16; x++ {
		dx := float64(x) + 0.5 - center[0]
		for z := baseZ; z < baseZ+16; z++ {
			dz := float64(z) + 0.5 - center[2]
			remaining := s.cache.radiusSquared - dx*dx - dz*dz
			if remaining < 0 {
				continue
			}
			dy := math.Sqrt(remaining)
			minY := int(math.Ceil(center[1] - dy - 0.5))
			maxY := int(math.Floor(center[1] + dy - 0.5))
			for y := minY; y <= maxY; y++ {
				position := [3]int32{int32(x), int32(y), int32(z)}
				delete(s.cache.cells, position)
				state, ok := w.State(x, y, z)
				if !ok {
					s.cache.cells[position] = cellUnloaded
					continue
				}
				info := infoForState(state)
				if info.solid {
					s.cache.cells[position] = cellSolid
				}
				if info.mask != 0 {
					s.cache.blocks = append(s.cache.blocks, cachedBlock{position: position, mask: info.mask})
				}
			}
		}
	}
}

func insideSphere(position [3]int32, center [3]float64, radius float64) bool {
	dx := float64(position[0]) + 0.5 - center[0]
	dy := float64(position[1]) + 0.5 - center[1]
	dz := float64(position[2]) + 0.5 - center[2]
	return dx*dx+dy*dy+dz*dz <= radius*radius
}

func (s *Sensor) scanRegion(w World, center [3]float64, radius float64, oldCenter [3]float64, oldRadius float64, skipOld bool) {
	minX := int(math.Ceil(center[0] - radius - 0.5))
	maxX := int(math.Floor(center[0] + radius - 0.5))
	minZ := int(math.Ceil(center[2] - radius - 0.5))
	maxZ := int(math.Floor(center[2] + radius - 0.5))
	radiusSquared := radius * radius
	oldRadiusSquared := oldRadius * oldRadius
	for x := minX; x <= maxX; x++ {
		dx := float64(x) + 0.5 - center[0]
		for z := minZ; z <= maxZ; z++ {
			dz := float64(z) + 0.5 - center[2]
			remaining := radiusSquared - dx*dx - dz*dz
			if remaining < 0 {
				continue
			}
			dy := math.Sqrt(remaining)
			minY := int(math.Ceil(center[1] - dy - 0.5))
			maxY := int(math.Floor(center[1] + dy - 0.5))
			for y := minY; y <= maxY; y++ {
				position := [3]int32{int32(x), int32(y), int32(z)}
				if skipOld {
					oldX := float64(x) + 0.5 - oldCenter[0]
					oldY := float64(y) + 0.5 - oldCenter[1]
					oldZ := float64(z) + 0.5 - oldCenter[2]
					if oldX*oldX+oldY*oldY+oldZ*oldZ <= oldRadiusSquared {
						continue
					}
				}
				state, ok := w.State(x, y, z)
				if skipOld {
					delete(s.cache.cells, position)
				}
				if !ok {
					s.cache.cells[position] = cellUnloaded
					continue
				}
				info := infoForState(state)
				if info.solid {
					s.cache.cells[position] = cellSolid
				}
				if info.mask != 0 {
					s.cache.blocks = append(s.cache.blocks, cachedBlock{position: position, mask: info.mask})
				}
			}
		}
	}
}

func (c *blockCache) contains(position [3]int32) bool {
	dx := float64(position[0]) + 0.5 - c.center[0]
	dy := float64(position[1]) + 0.5 - c.center[1]
	dz := float64(position[2]) + 0.5 - c.center[2]
	return dx*dx+dy*dy+dz*dz <= c.radiusSquared
}

func (c *blockCache) cell(position [3]int32) cellState {
	if !c.contains(position) {
		return cellUnloaded
	}
	return c.cells[position]
}

func distance(a, b [3]float64) float64 {
	x := a[0] - b[0]
	y := a[1] - b[1]
	z := a[2] - b[2]
	return math.Sqrt(x*x + y*y + z*z)
}

type accumulator struct {
	sight   uint64
	smell   uint64
	looming uint64
}

func fixed(value float64) uint64 {
	if value <= 0 {
		return 0
	}
	if value >= 1 {
		return uint64(fixedScale)
	}
	return uint64(value*fixedScale + 0.5)
}

// Many independent things add in fixed point; both sides share 1-exp(-total) in proportion to their raw sums.
func saturated(sum uint64) float64 {
	value := -math.Expm1(-float64(sum) / fixedScale)
	if value >= 1 {
		return math.Nextafter(1, 0)
	}
	return value
}

func (a *accumulator) addSight(value float64)   { a.sight += fixed(value) }
func (a *accumulator) addSmell(value float64)   { a.smell += fixed(value) }
func (a *accumulator) addLooming(value float64) { a.looming += fixed(value) }

func shareSignal(left, right uint64) (float64, float64) {
	total := left + right
	if total == 0 {
		return 0, 0
	}
	level := saturated(total)
	return level * float64(left) / float64(total), level * float64(right) / float64(total)
}

func balancedSignals(left, right accumulator) (Signal, Signal) {
	leftSight, rightSight := shareSignal(left.sight, right.sight)
	leftSmell, rightSmell := shareSignal(left.smell, right.smell)
	leftLooming, rightLooming := shareSignal(left.looming, right.looming)
	return Signal{Sight: leftSight, Smell: leftSmell, Looming: leftLooming}, Signal{Sight: rightSight, Smell: rightSmell, Looming: rightLooming}
}
