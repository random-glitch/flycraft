package senses

import "math"

func (c *blockCache) visible(eye, target [3]float64, targetBlock [3]int32, ignoreTarget bool) bool {
	delta := [3]float64{target[0] - eye[0], target[1] - eye[1], target[2] - eye[2]}
	current := [3]int32{int32(math.Floor(eye[0])), int32(math.Floor(eye[1])), int32(math.Floor(eye[2]))}
	destination := [3]int32{int32(math.Floor(target[0])), int32(math.Floor(target[1])), int32(math.Floor(target[2]))}
	var step [3]int32
	var maximum, increment [3]float64
	for axis := range 3 {
		increment[axis] = math.Inf(1)
		maximum[axis] = math.Inf(1)
		switch {
		case delta[axis] > 0:
			step[axis] = 1
			maximum[axis] = (float64(current[axis]) + 1 - eye[axis]) / delta[axis]
			increment[axis] = 1 / delta[axis]
		case delta[axis] < 0:
			step[axis] = -1
			increment[axis] = -1 / delta[axis]
			if eye[axis] == float64(current[axis]) {
				current[axis]--
				maximum[axis] = increment[axis]
			} else {
				maximum[axis] = (eye[axis] - float64(current[axis])) / -delta[axis]
			}
		}
	}
	if !c.contains(current) || !c.contains(destination) {
		return false
	}
	for range 256 {
		atDestination := current == destination
		if atDestination && ignoreTarget {
			return true
		}
		if c.rayCell(current, eye, delta) != 0 {
			return false
		}
		if atDestination {
			return true
		}
		next := math.Min(maximum[0], math.Min(maximum[1], maximum[2]))
		if math.IsInf(next, 1) || next >= 1 {
			if ignoreTarget {
				return true
			}
			return c.rayCell(destination, eye, delta) == 0
		}
		for axis := range 3 {
			if maximum[axis] == next {
				current[axis] += step[axis]
				maximum[axis] += increment[axis]
			}
		}
	}
	return false
}

func (c *blockCache) rayCell(position [3]int32, eye, delta [3]float64) cellState {
	onBoundary := false
	for axis := range 3 {
		if delta[axis] == 0 && eye[axis] == math.Floor(eye[axis]) {
			onBoundary = true
			break
		}
	}
	if !onBoundary {
		return c.cells[position]
	}
	var positions [8][3]int32
	positions[0] = position
	count := 1
	for axis := range 3 {
		if delta[axis] == 0 && eye[axis] == math.Floor(eye[axis]) {
			previous := count
			for i := 0; i < previous; i++ {
				adjacent := positions[i]
				adjacent[axis]--
				positions[count] = adjacent
				count++
			}
		}
	}
	for i := 0; i < count; i++ {
		if cell := c.cells[positions[i]]; cell != 0 {
			return cell
		}
	}
	return 0
}
