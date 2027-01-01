// Package body is the fly's Minecraft player. It never chooses a target or a direction; it only carries out key presses.
package body

import "math"

// Box is a solid part of a block, measured from the block's low corner.
type Box struct{ Min, Max [3]float64 }

// Block is what movement needs to know about one block. The zero Block is air.
type Block struct {
	Boxes    []Box
	Friction float64 // 0 means the normal 0.6
	Water    float64 // height of the water surface in the block, 0 if dry
}

// World gives the block at whole-number coordinates. Callers must not modify the returned Boxes.
type World interface {
	At(x, y, z int) Block
}

// Input is the keys held during one tick. Yaw is in degrees: 0 faces +Z, 90 faces -X.
type Input struct {
	Forward, Left float64 // -1, 0 or 1
	Jump, Sprint  bool
	Yaw           float64
}

// Mover is the player's body. Pos is the middle of its feet. Vel is in blocks per tick.
type Mover struct {
	Pos, Vel [3]float64
	OnGround bool
	HitWall  bool // the last tick was stopped sideways by something solid

	jumpDelay int
}

// Tick advances one game tick (50 ms). See docs/tasks/02-movement.md for the exact rules.
func (m *Mover) Tick(w World, in Input) {
	if m.jumpDelay > 0 {
		m.jumpDelay--
	}
	for i := range m.Vel {
		if math.Abs(m.Vel[i]) < 0.003 {
			m.Vel[i] = 0
		}
	}

	depth := m.depth(w, playerBox(m.Pos))
	if in.Jump {
		if depth > 0 && !(m.OnGround && depth <= 0.4) {
			if depth > 0.4 || m.jumpDelay != 0 {
				m.Vel[1] += 0.04
			}
			if depth <= 0.4 && m.jumpDelay == 0 {
				m.leap(in.Sprint, in.Yaw)
			}
		} else if m.OnGround && m.jumpDelay == 0 {
			m.leap(in.Sprint, in.Yaw)
		}
	} else {
		m.jumpDelay = 0
	}

	forward, left := in.Forward*0.98, in.Left*0.98
	if depth > 0 {
		y0 := m.Pos[1]
		drag := 0.8
		if in.Sprint {
			drag = 0.9
		}
		m.push(forward, left, 0.02, in.Yaw)
		m.move(w)
		m.Vel[0] *= drag
		m.Vel[1] *= 0.8
		m.Vel[2] *= drag
		if !in.Sprint {
			m.Vel[1] -= 0.005
		}
		if m.HitWall {
			p := [3]float64{m.Pos[0] + m.Vel[0], y0 + m.Vel[1] + 0.6, m.Pos[2] + m.Vel[2]}
			b := playerBox(p)
			hit := boxHitsSolid(w, b)
			if !hit && m.depth(w, b) == 0 {
				m.Vel[1] = 0.3
			}
		}
		return
	}

	slip := 0.6
	below := w.At(int(math.Floor(m.Pos[0])), int(math.Floor(m.Pos[1]-0.500001)), int(math.Floor(m.Pos[2])))
	if below.Friction != 0 {
		slip = below.Friction
	}
	speed, drag := 0.02, 0.91
	if m.OnGround {
		if in.Sprint {
			speed = 0.13
		} else {
			speed = 0.1
		}
		speed = speed * 0.216 / (slip * slip * slip)
		drag = slip * 0.91
	} else if in.Sprint {
		speed = 0.026
	}
	m.push(forward, left, speed, in.Yaw)
	m.move(w)
	m.Vel[0] *= drag
	m.Vel[1] = (m.Vel[1] - 0.08) * 0.98
	m.Vel[2] *= drag
}
