package senses

import (
	"math"
	"math/bits"
	"strings"
)

const blockSize = 0.8660254037844386

type viewBasis struct {
	forwardX, forwardZ float64
	leftX, leftZ       float64
}

func basisForYaw(yaw float64) viewBasis {
	normalized := math.Mod(yaw, 360)
	if normalized < 0 {
		normalized += 360
	}
	switch normalized {
	case 0:
		return viewBasis{forwardZ: 1, leftX: 1}
	case 90:
		return viewBasis{forwardX: -1, leftZ: 1}
	case 180:
		return viewBasis{forwardZ: -1, leftX: -1}
	case 270:
		return viewBasis{forwardX: 1, leftZ: -1}
	}
	radians := normalized * math.Pi / 180
	sine, cosine := math.Sin(radians), math.Cos(radians)
	return viewBasis{forwardX: -sine, forwardZ: cosine, leftX: cosine, leftZ: sine}
}

func canonicalName(name string) string {
	if name != "" && !strings.Contains(name, ":") {
		return "minecraft:" + name
	}
	return name
}

func droppedItemInfo(name string) entityInfo {
	name = canonicalName(name)
	if mask := foodItems[name]; mask != 0 {
		return entityInfo{mask: mask, width: 0.25, height: 0.25}
	}
	if mask := usefulItems[name]; mask != 0 {
		return entityInfo{mask: mask, width: 0.25, height: 0.25}
	}
	if blockKinds[name] != 0 {
		return entityInfo{mask: usefulMask, width: 0.25, height: 0.25}
	}
	return entityInfo{}
}

func entityInfoFor(entity Entity) entityInfo {
	kind := canonicalName(entity.Kind)
	if kind == "minecraft:item" {
		return droppedItemInfo(entity.Item)
	}
	return creatureKinds[kind]
}

func (s *Sensor) Tick(w World, in Input) Reading {
	return s.tick(w, in, true)
}

func (s *Sensor) tick(w World, in Input, allowCache bool) Reading {
	eye := [3]float64{in.Feet[0], in.Feet[1] + in.EyeHeight, in.Feet[2]}
	basis := basisForYaw(in.Yaw)
	if allowCache {
		s.prepareBlocks(w, eye)
	} else {
		s.cache.reset(w, eye, fullScanRadius, 0, false)
		s.scanRegion(w, eye, fullScanRadius, eye, 0, false)
	}
	s.things = s.things[:0]
	s.sums = [KindCount][2]accumulator{}
	s.touches = [KindCount][2]bool{}
	if s.nextHistory == nil {
		s.nextHistory = make(map[int64][3]float64)
	}
	clear(s.nextHistory)

	for _, cached := range s.cache.blocks {
		position := [3]float64{float64(cached.position[0]) + 0.5, float64(cached.position[1]) + 0.5, float64(cached.position[2]) + 0.5}
		s.addThing(eye, basis, position, cached.mask, 1, 1, blockSize, false, position, s.previousEye, s.haveEye, cached.position, true)
	}
	s.addDeepDrops(eye, basis, in.Feet)
	for _, entity := range in.Entities {
		info := entityInfoFor(entity)
		if info.mask == 0 {
			continue
		}
		center := [3]float64{entity.Position[0], entity.Position[1] + info.height/2, entity.Position[2]}
		s.nextHistory[entity.ID] = center
		previous, existed := s.history[entity.ID]
		target := [3]int32{int32(math.Floor(center[0])), int32(math.Floor(center[1])), int32(math.Floor(center[2]))}
		size := math.Sqrt(2*info.width*info.width+info.height*info.height) / 2
		s.addThing(eye, basis, center, info.mask, info.width, info.height, size, true, previous, s.previousEye, s.haveEye && existed, target, false)
	}
	var reading Reading
	for kind := Kind(0); kind < KindCount; kind++ {
		left, right := balancedSignals(s.sums[kind][0], s.sums[kind][1])
		left.Touch = s.touches[kind][0]
		right.Touch = s.touches[kind][1]
		reading.Left[kind] = left
		reading.Right[kind] = right
	}
	reading.Things = s.things
	s.history, s.nextHistory = s.nextHistory, s.history
	s.previousEye = eye
	s.haveEye = true
	return reading
}

func (s *Sensor) addThing(eye [3]float64, basis viewBasis, position [3]float64, mask kindMask, width, height, size float64, entity bool, previous, previousEye [3]float64, havePrevious bool, targetBlock [3]int32, ignoreTarget bool) {
	delta := [3]float64{position[0] - eye[0], position[1] - eye[1], position[2] - eye[2]}
	forward := delta[0]*basis.forwardX + delta[2]*basis.forwardZ
	left := delta[0]*basis.leftX + delta[2]*basis.leftZ
	vertical := delta[1]
	distanceSquared := forward*forward + left*left + vertical*vertical
	if distanceSquared > smellRange*smellRange {
		return
	}
	distance := math.Sqrt(distanceSquared)
	leftWeight, rightWeight := 0.5, 0.5
	front := 1.0
	if distance > 0 {
		balance := 0.5 * math.Abs(left) / distance
		if left > 0 {
			leftWeight, rightWeight = 0.5+balance, 0.5-balance
		} else if left < 0 {
			leftWeight, rightWeight = 0.5-balance, 0.5+balance
		}
		front = math.Max(forward/distance, 0)
	}
	closing := 0.0
	if havePrevious {
		if entity {
			closing = distanceBetween(previousEye, previous) - distance
		} else if distance > 0 {
			movement := [3]float64{eye[0] - previousEye[0], eye[1] - previousEye[1], eye[2] - previousEye[2]}
			closing = (movement[0]*delta[0] + movement[1]*delta[1] + movement[2]*delta[2]) / distance
		}
	}
	touchDistance := math.Inf(1)
	reach := blockReach
	if entity {
		reach = creatureReach
	}
	if distance <= reach+size {
		x := math.Max(math.Abs(forward)-width/2, 0)
		y := math.Max(math.Abs(vertical)-height/2, 0)
		z := math.Max(math.Abs(left)-width/2, 0)
		touchDistance = math.Sqrt(x*x + y*y + z*z)
	}
	angle := bearingDegrees(left, forward)
	visible := false
	apparent := 0.0
	visibleRange := sightRange
	if entity {
		visibleRange = entitySightRange
	}
	if distance <= visibleRange && front > 0 {
		visible = s.cache.visible(eye, position, targetBlock, ignoreTarget)
		if visible {
			apparent = math.Atan2(size, distance) * 2 / math.Pi
		}
	}
	looming := 0.0
	if entity && closing > 0 && visible {
		denominator := math.Max(distance*distance+size*size, 1e-9)
		looming = 8 * closing * size / denominator * front
	}
	smell := math.Max(1-distance/smellRange, 0)
	displayPosition := [3]float32{float32(position[0]), float32(position[1]), float32(position[2])}
	displayDistance := distance
	displayAngle := angle
	displayClosing := closing
	if mask&(mask-1) == 0 {
		kind := Kind(bits.TrailingZeros16(uint16(mask)))
		sums := &s.sums[kind]
		s.things = append(s.things, Thing{Kind: kind, Position: displayPosition, Distance: displayDistance, Angle: displayAngle, ClosingSpeed: displayClosing})
		if touchDistance <= reach {
			touches := &s.touches[kind]
			if leftWeight >= 0.5-1e-12 {
				touches[0] = true
			}
			if rightWeight >= 0.5-1e-12 {
				touches[1] = true
			}
		}
		sums[0].addSmell(smell * leftWeight)
		sums[1].addSmell(smell * rightWeight)
		if visible {
			sight := apparent * front
			sums[0].addSight(sight * leftWeight)
			sums[1].addSight(sight * rightWeight)
			if kind == Danger {
				sums[0].addLooming(looming * leftWeight)
				sums[1].addLooming(looming * rightWeight)
			}
		}
		return
	}
	remaining := mask
	for remaining != 0 {
		bit := remaining & -remaining
		kind := Kind(bits.TrailingZeros16(uint16(bit)))
		sums := &s.sums[kind]
		remaining &^= bit
		s.things = append(s.things, Thing{Kind: kind, Position: displayPosition, Distance: displayDistance, Angle: displayAngle, ClosingSpeed: displayClosing})
		if touchDistance <= reach {
			touches := &s.touches[kind]
			if leftWeight >= 0.5-1e-12 {
				touches[0] = true
			}
			if rightWeight >= 0.5-1e-12 {
				touches[1] = true
			}
		}
		sums[0].addSmell(smell * leftWeight)
		sums[1].addSmell(smell * rightWeight)
		if visible {
			sight := apparent * front
			sums[0].addSight(sight * leftWeight)
			sums[1].addSight(sight * rightWeight)
			if kind == Danger {
				sums[0].addLooming(looming * leftWeight)
				sums[1].addLooming(looming * rightWeight)
			}
		}
	}
}

func distanceBetween(a, b [3]float64) float64 {
	x := a[0] - b[0]
	y := a[1] - b[1]
	z := a[2] - b[2]
	return math.Sqrt(x*x + y*y + z*z)
}

func (s *Sensor) addDeepDrops(eye [3]float64, basis viewBasis, feet [3]float64) {
	centerX := int(math.Floor(feet[0]))
	centerZ := int(math.Floor(feet[2]))
	startY := int(math.Floor(feet[1])) - 1
	for x := centerX - deepDropRange; x <= centerX+deepDropRange; x++ {
		dx := float64(x) + 0.5 - feet[0]
		for z := centerZ - deepDropRange; z <= centerZ+deepDropRange; z++ {
			dz := float64(z) + 0.5 - feet[2]
			if dx*dx+dz*dz > float64(deepDropRange*deepDropRange) {
				continue
			}
			drop := deepDropScan
			unknown := false
			for depth := 0; depth < deepDropScan; depth++ {
				cell := s.cache.cell([3]int32{int32(x), int32(startY - depth), int32(z)})
				if cell == cellUnloaded {
					unknown = true
					break
				}
				if cell == cellSolid {
					drop = depth
					break
				}
			}
			if unknown || drop < deepDropMinimum {
				continue
			}
			position := [3]float64{float64(x) + 0.5, float64(startY) + 0.5, float64(z) + 0.5}
			target := [3]int32{int32(x), int32(startY), int32(z)}
			s.addThing(eye, basis, position, hazardMask, 1, 1, blockSize, false, position, s.previousEye, s.haveEye, target, false)
		}
	}
}
