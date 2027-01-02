package player

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/Tnze/go-mc/data/packetid"
	pk "github.com/Tnze/go-mc/net/packet"
)

// Op is an order in progress. It finishes over many ticks while the player
// keeps walking. Wait blocks until it does, and returns what went wrong, or
// nil when it is done. Cancel stops it part way through.
type Op struct {
	done chan struct{}
	err  error
	s    *Session
}

// Wait blocks until the order finishes and reports how it went.
func (o *Op) Wait() error {
	<-o.done
	return o.err
}

// Cancel stops the order part way through. It is safe to call more than once.
func (o *Op) Cancel() {
	o.s.mu.Lock()
	defer o.s.mu.Unlock()
	if o.s.op == nil || o.s.op.op != o {
		return
	}
	var err error
	switch o.s.op.kind {
	case opDig:
		if o.s.op.started {
			seq := o.s.nextSeqLocked()
			err = o.s.write(pk.Marshal(packetid.ServerboundPlayerAction, pk.VarInt(1),
				pk.Position{X: o.s.op.target[0], Y: o.s.op.target[1], Z: o.s.op.target[2]},
				pk.Byte(o.s.op.face), pk.VarInt(seq)))
		}
	case opEat:
		seq := o.s.nextSeqLocked()
		err = o.s.write(pk.Marshal(packetid.ServerboundPlayerAction, pk.VarInt(9),
			pk.Position{}, pk.Byte(0), pk.VarInt(seq)))
	}
	if err != nil {
		o.s.finishOpLocked(err)
		return
	}
	o.s.finishOpLocked(fmt.Errorf("player: cancelled"))
}

type opKind int

const (
	opDig opKind = iota
	opHit
	opEat
	opPlace
)

type activeOp struct {
	op          *Op
	kind        opKind
	target      [3]int // dig target, or the block Place clicks against
	face        byte
	damage      float64 // dig progress, in block damage
	started     bool    // dig: the start packet has gone
	waiting     bool    // dig: the stop packet has gone, waiting on the block
	origState   int     // dig: the block state when the order began
	placePos    [3]int  // place: where the block lands
	placeSeq    int32
	placeOrig   int
	entity      int32
	slot        int // eat: the hotbar slot being eaten from
	beforeCount int // eat: the stack count before
	deadline    time.Time
}

// faceOffset is the block step for each face: 0 down, 1 up, 2 north, 3
// south, 4 west, 5 east.
var faceOffset = [6][3]int{
	{0, -1, 0}, {0, 1, 0}, {0, 0, -1}, {0, 0, 1}, {-1, 0, 0}, {1, 0, 0},
}

func (s *Session) nextSeqLocked() int32 {
	s.seq++
	return s.seq
}

// beginOpLocked starts an order. Caller holds mu.
func (s *Session) beginOpLocked(kind opKind) (*Op, error) {
	if s.op != nil {
		return nil, fmt.Errorf("player: hands busy")
	}
	if !s.readyLocked() {
		return nil, fmt.Errorf("player: not ready")
	}
	op := &Op{done: make(chan struct{}), s: s}
	s.op = &activeOp{op: op, kind: kind}
	return op, nil
}

func (s *Session) finishOpLocked(err error) {
	if s.op == nil {
		return
	}
	op := s.op
	op.op.err = err
	s.op = nil
	close(op.op.done)
}

// Dig breaks the block at target, facing face. The block must be in reach
// and breakable. The order completes when the server reports the block
// changed, and the drop falls where it falls.
func (s *Session) Dig(target [3]int, face byte) (*Op, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if face > 5 {
		return nil, fmt.Errorf("player: face %d is not a block face", face)
	}
	state, ok := s.world.State(target[0], target[1], target[2])
	if !ok {
		return nil, fmt.Errorf("player: column at %v is not loaded", target)
	}
	info, ok := digInfoFor(state)
	if !ok {
		return nil, fmt.Errorf("player: unknown block state %d", state)
	}
	if info.hardness < 0 {
		return nil, fmt.Errorf("player: %s cannot be broken", blockName(state))
	}
	if !s.inReachLocked(target) {
		return nil, fmt.Errorf("player: %v is out of reach", target)
	}
	op, err := s.beginOpLocked(opDig)
	if err != nil {
		return nil, err
	}
	seq := s.nextSeqLocked()
	if err := s.write(pk.Marshal(packetid.ServerboundPlayerAction, pk.VarInt(0),
		pk.Position{X: target[0], Y: target[1], Z: target[2]}, pk.Byte(face), pk.VarInt(seq))); err != nil {
		s.finishOpLocked(err)
		return nil, err
	}
	s.op.target, s.op.face, s.op.origState, s.op.started = target, face, state, true
	s.lookTarget = faceCenter(target, face)
	s.hasLookTarget = true
	return op, nil
}

// Hit strikes the entity, waiting out the weapon's cooldown first. The
// entity must be nearby and in reach.
func (s *Session) Hit(entityID int32) (*Op, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.entities[entityID]
	if !ok {
		return nil, fmt.Errorf("player: no entity %d nearby", entityID)
	}
	if !s.entityInReachLocked(e) {
		return nil, fmt.Errorf("player: entity %d is out of reach", entityID)
	}
	op, err := s.beginOpLocked(opHit)
	if err != nil {
		return nil, err
	}
	s.op.entity = entityID
	return op, nil
}

// Eat eats the food in hand. The order completes when the server takes the
// item off the stack.
func (s *Session) Eat() (*Op, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	held := s.heldItemLocked()
	if held == nil {
		return nil, fmt.Errorf("player: nothing in hand")
	}
	food := held.Food()
	if food == nil {
		return nil, fmt.Errorf("player: %s is not food", held.Name())
	}
	if s.food >= 20 && !bool(food.CanAlwaysEat) {
		return nil, fmt.Errorf("player: not hungry")
	}
	op, err := s.beginOpLocked(opEat)
	if err != nil {
		return nil, err
	}
	seq := s.nextSeqLocked()
	if err := s.write(pk.Marshal(packetid.ServerboundSwing, pk.Byte(0))); err != nil {
		s.finishOpLocked(err)
		return nil, err
	}
	if err := s.write(pk.Marshal(packetid.ServerboundUseItem, pk.VarInt(0), pk.VarInt(seq),
		pk.Float(float32(s.currentYaw)), pk.Float(float32(s.currentPitch)))); err != nil {
		s.finishOpLocked(err)
		return nil, err
	}
	s.op.slot = s.hotbar
	s.op.beforeCount = held.Count
	s.op.deadline = time.Now().Add(5 * time.Second)
	return op, nil
}

// Place puts the block in hand against the face of adjacent. The order
// completes when the server reports the new block, or when it answers the
// sequence number without changing anything.
func (s *Session) Place(adjacent [3]int, face byte) (*Op, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	held := s.heldItemLocked()
	if held == nil {
		return nil, fmt.Errorf("player: nothing in hand")
	}
	if !isBlockItem(held) {
		return nil, fmt.Errorf("player: %s is not a block", held.Name())
	}
	if face > 5 {
		return nil, fmt.Errorf("player: face %d is not a block face", face)
	}
	pos := [3]int{
		adjacent[0] + faceOffset[face][0],
		adjacent[1] + faceOffset[face][1],
		adjacent[2] + faceOffset[face][2],
	}
	if state, ok := s.world.State(pos[0], pos[1], pos[2]); !ok || state != 0 {
		return nil, fmt.Errorf("player: %v is not empty", pos)
	}
	if !s.inReachLocked(adjacent) {
		return nil, fmt.Errorf("player: %v is out of reach", adjacent)
	}
	op, err := s.beginOpLocked(opPlace)
	if err != nil {
		return nil, err
	}
	seq := s.nextSeqLocked()
	if err := s.write(pk.Marshal(packetid.ServerboundUseItemOn, pk.VarInt(0),
		pk.Position{X: adjacent[0], Y: adjacent[1], Z: adjacent[2]},
		pk.VarInt(int32(face)), pk.Float(0.5), pk.Float(0.5), pk.Float(0.5),
		pk.Boolean(s.insideBlockLocked(adjacent)), pk.VarInt(seq))); err != nil {
		s.finishOpLocked(err)
		return nil, err
	}
	s.op.target = adjacent
	s.op.face = face
	s.op.placePos = pos
	s.op.placeSeq = seq
	s.op.placeOrig = 0
	s.lookTarget = faceCenter(adjacent, face)
	s.hasLookTarget = true
	return op, nil
}

// Command runs a server command without the leading slash.
func (s *Session) Command(cmd string) error {
	if len(cmd) > 256 {
		return fmt.Errorf("player: command %q is too long", cmd)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.write(pk.Marshal(packetid.ServerboundChatCommand, pk.String(cmd)))
}

// StopLooking clears any look target, so the player keeps the yaw from the
// next tick's keys.
func (s *Session) StopLooking() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lookTarget = [3]float64{}
	s.hasLookTarget = false
}

// LookAt turns to the point, in feet coordinates. The turn happens on the
// next tick.
func (s *Session) LookAt(pos [3]float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lookTarget = pos
	s.hasLookTarget = true
}

// LookAtBlock turns to the centre of the block.
func (s *Session) LookAtBlock(x, y, z int) {
	s.LookAt([3]float64{float64(x) + 0.5, float64(y) + 0.5, float64(z) + 0.5})
}

// LookAtEntity turns to the entity.
func (s *Session) LookAtEntity(id int32) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.entities[id]
	if !ok {
		return fmt.Errorf("player: no entity %d nearby", id)
	}
	s.lookTarget = [3]float64{e.pos[0], e.pos[1] + 0.5, e.pos[2]}
	s.hasLookTarget = true
	return nil
}

// aimLocked gives the point the player should look at, if any. An order in
// progress aims first, then an explicit LookAt.
func (s *Session) aimLocked() ([3]float64, bool) {
	if s.op != nil {
		switch s.op.kind {
		case opDig, opPlace:
			return faceCenter(s.op.target, s.op.face), true
		case opHit:
			if e, ok := s.entities[s.op.entity]; ok {
				return [3]float64{e.pos[0], e.pos[1] + 0.5, e.pos[2]}, true
			}
		}
	}
	if s.hasLookTarget {
		return s.lookTarget, true
	}
	return [3]float64{}, false
}

// aimAt gives the yaw and pitch, in degrees, from the eye to a point.
// Yaw 0 is +Z, yaw 90 is -X; pitch is negative looking up.
func aimAt(eye, target [3]float64) (yaw, pitch float64) {
	dx := target[0] - eye[0]
	dy := target[1] - eye[1]
	dz := target[2] - eye[2]
	yaw = math.Atan2(-dx, dz) * 180 / math.Pi
	pitch = -math.Atan2(dy, math.Hypot(dx, dz)) * 180 / math.Pi
	return yaw, pitch
}

func (s *Session) inReachLocked(pos [3]int) bool {
	eye := [3]float64{s.mover.Pos[0], s.mover.Pos[1] + eyeHeight, s.mover.Pos[2]}
	return dist3(eye, [3]float64{float64(pos[0]) + 0.5, float64(pos[1]) + 0.5, float64(pos[2]) + 0.5}) <= 4.5
}

func (s *Session) entityInReachLocked(e entityInfo) bool {
	eye := [3]float64{s.mover.Pos[0], s.mover.Pos[1] + eyeHeight, s.mover.Pos[2]}
	return dist3(eye, [3]float64{e.pos[0], e.pos[1] + 0.5, e.pos[2]}) <= 4.5
}

// dist3 is the straight-line distance between two points.
func dist3(a, b [3]float64) float64 {
	dx, dy, dz := a[0]-b[0], a[1]-b[1], a[2]-b[2]
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}

func (s *Session) insideBlockLocked(pos [3]int) bool {
	eye := [3]float64{s.mover.Pos[0], s.mover.Pos[1] + eyeHeight, s.mover.Pos[2]}
	return eye[0] >= float64(pos[0]) && eye[0] < float64(pos[0])+1 &&
		eye[1] >= float64(pos[1]) && eye[1] < float64(pos[1])+1 &&
		eye[2] >= float64(pos[2]) && eye[2] < float64(pos[2])+1
}

// cooldownTicks is how long the held item needs to recharge, in ticks.
func cooldownTicks(held *Item) int {
	speed := 4.0
	if held != nil {
		switch name := held.Name(); {
		case strings.HasSuffix(name, "_sword"):
			speed = 1.6
		case strings.HasSuffix(name, "_pickaxe"):
			speed = 1.2
		case strings.HasSuffix(name, "_axe"):
			speed = 0.8
		case strings.HasSuffix(name, "_shovel"), strings.HasSuffix(name, "_hoe"):
			speed = 1.0
		case strings.HasSuffix(name, "_spear"), name == "trident":
			speed = 1.1
		case name == "mace":
			speed = 1.0
		}
	}
	return int(math.Ceil(20.0 / speed))
}

func (s *Session) expireOpLocked() {
	if s.op == nil || s.op.deadline.IsZero() || time.Now().Before(s.op.deadline) {
		return
	}
	switch s.op.kind {
	case opDig:
		s.finishOpLocked(fmt.Errorf("player: server did not confirm digging at %v", s.op.target))
	case opEat:
		s.finishOpLocked(fmt.Errorf("player: server did not confirm eating"))
	default:
		s.finishOpLocked(fmt.Errorf("player: order timed out"))
	}
}

// advanceOpLocked moves an order one tick forward. Caller holds mu.
func (s *Session) advanceOpLocked() {
	s.expireOpLocked()
	if s.op == nil {
		return
	}
	switch s.op.kind {
	case opDig:
		if !s.op.started || s.op.waiting {
			return
		}
		eyeBlock := s.world.At(int(math.Floor(s.mover.Pos[0])),
			int(math.Floor(s.mover.Pos[1]+eyeHeight)),
			int(math.Floor(s.mover.Pos[2])))
		s.op.damage += digDamage(s.heldItemLocked(), s.op.origState, s.mover.OnGround, eyeBlock.Water > 0)
		if s.op.damage >= 1.0 {
			seq := s.nextSeqLocked()
			if err := s.write(pk.Marshal(packetid.ServerboundPlayerAction, pk.VarInt(2),
				pk.Position{X: s.op.target[0], Y: s.op.target[1], Z: s.op.target[2]},
				pk.Byte(s.op.face), pk.VarInt(seq))); err != nil {
				s.finishOpLocked(err)
			} else {
				s.op.waiting = true
				s.op.deadline = time.Now().Add(5 * time.Second)
			}
		}
	case opHit:
		if s.attackCooldown > 0 {
			return
		}
		e, ok := s.entities[s.op.entity]
		if !ok {
			s.finishOpLocked(fmt.Errorf("player: entity %d is gone", s.op.entity))
			return
		}
		if !s.entityInReachLocked(e) {
			s.finishOpLocked(fmt.Errorf("player: entity %d is out of reach", s.op.entity))
			return
		}
		if err := s.write(pk.Marshal(packetid.ServerboundInteract, pk.VarInt(s.op.entity), pk.VarInt(1), pk.Boolean(false))); err != nil {
			s.finishOpLocked(err)
			return
		}
		if err := s.write(pk.Marshal(packetid.ServerboundSwing, pk.Byte(0))); err != nil {
			s.finishOpLocked(err)
			return
		}
		s.attackCooldown = cooldownTicks(s.heldItemLocked())
		s.finishOpLocked(nil)
	}
}

// opBlockLocked is called when the server reports a block changed.
func (s *Session) opBlockLocked(pos pk.Position, state int) {
	if s.op == nil {
		return
	}
	switch s.op.kind {
	case opDig:
		if s.op.waiting && pos.X == s.op.target[0] && pos.Y == s.op.target[1] && pos.Z == s.op.target[2] && state != s.op.origState {
			s.finishOpLocked(nil)
		}
	case opPlace:
		if pos.X == s.op.placePos[0] && pos.Y == s.op.placePos[1] && pos.Z == s.op.placePos[2] && state != s.op.placeOrig {
			s.finishOpLocked(nil)
		}
	}
}

// opAckLocked is called when the server answers a sequence number.
func (s *Session) opAckLocked(seq int32) {
	if s.op == nil || s.op.kind != opPlace || seq != s.op.placeSeq {
		return
	}
	if state, ok := s.world.State(s.op.placePos[0], s.op.placePos[1], s.op.placePos[2]); !ok || state == s.op.placeOrig {
		s.finishOpLocked(fmt.Errorf("player: block did not place at %v", s.op.placePos))
	}
}

// opInventoryLocked is called when the server reports a window slot changed.
func (s *Session) opInventoryLocked(windowID int, slot int16, it *Item) {
	if s.op == nil || s.op.kind != opEat || windowID != 0 || localSlotForWindow(windowID, slot) != s.op.slot {
		return
	}
	if it == nil || it.Count < s.op.beforeCount {
		s.finishOpLocked(nil)
	}
}

// opDeathLocked is called when the player dies.
func (s *Session) opDeathLocked() {
	if s.op != nil {
		s.finishOpLocked(fmt.Errorf("player: died"))
	}
}

// opDisconnectLocked is called when the connection ends.
func (s *Session) opDisconnectLocked() {
	if s.op != nil {
		s.finishOpLocked(fmt.Errorf("player: disconnected"))
	}
}
