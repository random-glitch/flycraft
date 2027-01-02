// Package player puts the body on a Minecraft 1.21.1 server. Like body, it carries out key presses and never chooses them.
package player

import (
	"context"
	"encoding/hex"
	"fmt"
	"io"
	"math"
	"sync"
	"time"

	"github.com/Tnze/go-mc/bot"
	"github.com/Tnze/go-mc/bot/basic"
	pk "github.com/Tnze/go-mc/net/packet"
	"github.com/Tnze/go-mc/offline"

	"github.com/random-glitch/flycraft/body"
	"github.com/random-glitch/flycraft/world"
)

// Keys is what is held during one tick. Pitch is in degrees: -90 looks straight up, 90 straight down.
type Keys struct {
	body.Input
	Pitch float64
}

// Status is a copy of the player's state after the latest tick or server message.
type Status struct {
	Pos, Vel    [3]float64
	OnGround    bool
	HitWall     bool
	Ready       bool // placed by the server, alive, and standing in a loaded column
	Health      float64
	Food        int
	Ticks       int // ticks moved so far
	Corrections int // times the server moved the player, apart from the first placing after a join or respawn
	Deaths      int
	KickReason  string // the reason the server last kicked us, empty until it does
}

// sender is the part of bot.Conn that the session writes to.
type sender interface{ WritePacket(pk.Packet) error }

// Session is one player on one server. Its methods are safe to call from several goroutines.
type Session struct {
	mu      sync.Mutex
	clickMu sync.Mutex
	out     sender
	world   *world.World // the tests read this field; add the rest

	client      *bot.Client
	basicPlayer *basic.Player

	entity         int32
	hasSpawned     bool
	minY           int
	height         int
	mover          body.Mover
	placed         bool
	alive          bool
	deathReported  bool
	skipCorrection bool
	settle         bool
	sprintSent     bool
	currentYaw     float64
	currentPitch   float64

	lastSentPos     [3]float64
	lastSentYaw     float32
	lastSentPitch   float32
	lastSentGround  bool
	hasSentPosition bool
	sendCounter     int

	ticks        int
	corrections  int
	deaths       int
	health       float64
	food         int
	kickReason   string
	disconnected bool

	// Hands: one order at a time, plus the inventory and nearby entities.
	op             *activeOp
	lookTarget     [3]float64
	hasLookTarget  bool
	attackCooldown int
	seq            int32
	hotbar         int
	inventory      [localSlotCount]*Item
	cursor         *Item
	entities       map[int32]entityInfo
	slotVersion    map[[2]int]int
	contentVersion int
	notify         chan struct{}
	grid           [9]*Item
	result         *Item
	windowID       int
	windowState    int32
	windowReady    bool
}

func newSession(out sender, w *world.World) *Session {
	return &Session{
		out: out, world: w,
		notify:      make(chan struct{}, 1),
		entities:    make(map[int32]entityInfo),
		slotVersion: make(map[[2]int]int),
	}
}

// spawn starts a life: after a join, and after each respawn packet. height is the dimension's height in blocks.
func (s *Session) spawn(entity int32, minY, height int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.spawnLocked(entity, minY, height)
}

func (s *Session) spawnLocked(entity int32, minY, height int) error {
	if !s.hasSpawned || (s.entity == 0 && entity != 0) {
		s.entity = entity
	}
	s.hasSpawned = true
	s.minY, s.height = minY, height
	if s.world != nil {
		s.world.Clear(minY)
	}
	s.mover = body.Mover{}
	s.placed = false
	s.alive = true
	s.deathReported = false
	s.skipCorrection = true
	s.settle = false
	s.sprintSent = false
	s.currentYaw, s.currentPitch = 0, 0
	s.lastSentPos = [3]float64{}
	s.lastSentYaw, s.lastSentPitch = 0, 0
	s.lastSentGround = false
	s.hasSentPosition = false
	s.sendCounter = 0
	if s.op != nil {
		s.finishOpLocked(fmt.Errorf("player: respawned"))
	}
	s.op = nil
	s.lookTarget = [3]float64{}
	s.hasLookTarget = false
	s.attackCooldown = 0
	s.seq = 0
	s.hotbar = 0
	s.inventory = [localSlotCount]*Item{}
	s.cursor = nil
	s.entities = make(map[int32]entityInfo)
	s.slotVersion = make(map[[2]int]int)
	s.contentVersion = 0
	s.grid = [9]*Item{}
	s.result = nil
	s.windowID = 0
	s.windowState = 0
	s.windowReady = false
	return nil
}

// handle deals with one play packet from the server. It ignores those it has no use for. It must not keep p.Data.
func (s *Session) handle(p pk.Packet) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.handleLocked(p)
}

// Tick holds keys for one game tick, moves the body and tells the server. While not Ready it does nothing.
func (s *Session) Tick(k Keys) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expireOpLocked()
	if !s.readyLocked() {
		return nil
	}
	if k.Sprint != s.sprintSent {
		action := pk.VarInt(4)
		if k.Sprint {
			action = 3
		}
		if err := s.write(pk.Marshal(packetIDServerboundPlayerCommand, pk.VarInt(s.entity), action, pk.VarInt(0))); err != nil {
			return err
		}
		s.sprintSent = k.Sprint
	}
	yaw, pitch := k.Yaw, k.Pitch
	if target, ok := s.aimLocked(); ok {
		eye := [3]float64{s.mover.Pos[0], s.mover.Pos[1] + eyeHeight, s.mover.Pos[2]}
		yaw, pitch = aimAt(eye, target)
	}
	s.currentYaw, s.currentPitch = yaw, pitch
	if s.settle {
		// The body applies gravity after moving. Apply that step before the first
		// move after a placing, so a placing on a block starts grounded.
		s.mover.Vel[1] = (s.mover.Vel[1] - 0.08) * 0.98
		s.settle = false
	}
	s.mover.Tick(s.world, k.Input)
	s.ticks++
	s.sendCounter++
	if s.attackCooldown > 0 {
		s.attackCooldown--
	}
	s.advanceOpLocked()

	moved := !s.hasSentPosition
	turned := !s.hasSentPosition || float32(yaw) != s.lastSentYaw || float32(pitch) != s.lastSentPitch
	groundChanged := !s.hasSentPosition || s.mover.OnGround != s.lastSentGround
	if s.hasSentPosition {
		dx := s.mover.Pos[0] - s.lastSentPos[0]
		dy := s.mover.Pos[1] - s.lastSentPos[1]
		dz := s.mover.Pos[2] - s.lastSentPos[2]
		moved = dx*dx+dy*dy+dz*dz > (2e-4)*(2e-4) || s.sendCounter >= 20
	}

	onGround := s.mover.OnGround

	var packet pk.Packet
	switch {
	case moved && turned:
		packet = pk.Marshal(packetIDServerboundMovePlayerPosRot,
			pk.Double(s.mover.Pos[0]), pk.Double(s.mover.Pos[1]), pk.Double(s.mover.Pos[2]),
			pk.Float(yaw), pk.Float(pitch), pk.Boolean(onGround))
	case moved:
		packet = pk.Marshal(packetIDServerboundMovePlayerPos,
			pk.Double(s.mover.Pos[0]), pk.Double(s.mover.Pos[1]), pk.Double(s.mover.Pos[2]), pk.Boolean(onGround))
	case turned:
		packet = pk.Marshal(packetIDServerboundMovePlayerRot, pk.Float(yaw), pk.Float(pitch), pk.Boolean(onGround))
	case groundChanged:
		packet = pk.Marshal(packetIDServerboundMovePlayerStatusOnly, pk.Boolean(onGround))
	default:
		return nil
	}
	if err := s.write(packet); err != nil {
		return err
	}
	if moved {
		s.lastSentPos = s.mover.Pos
		s.sendCounter = 0
	}
	if moved || turned {
		s.lastSentYaw, s.lastSentPitch = float32(yaw), float32(pitch)
	}
	s.lastSentGround = s.mover.OnGround
	s.hasSentPosition = true
	return nil
}

func (s *Session) readyLocked() bool {
	if !s.placed || !s.alive || s.world == nil {
		return false
	}
	x := int(math.Floor(s.mover.Pos[0]))
	y := int(math.Floor(s.mover.Pos[1] - 0.500001))
	z := int(math.Floor(s.mover.Pos[2]))
	_, ok := s.world.State(x, y, z)
	return ok
}

func (s *Session) write(packet pk.Packet) error {
	if s.out == nil {
		return fmt.Errorf("player: no packet sender")
	}
	if s.disconnected {
		return fmt.Errorf("player: disconnected")
	}
	return s.out.WritePacket(packet)
}

// Status reports the player's state.
func (s *Session) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Status{
		Pos: s.mover.Pos, Vel: s.mover.Vel, OnGround: s.mover.OnGround, HitWall: s.mover.HitWall,
		Ready: s.readyLocked(), Health: s.health, Food: s.food, Ticks: s.ticks,
		Corrections: s.corrections, Deaths: s.deaths, KickReason: s.kickReason,
	}
}

// BlockAt returns the block state at the position, and whether the column
// holding it is loaded.
func (s *Session) BlockAt(x, y, z int) (int, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.world == nil {
		return 0, false
	}
	return s.world.State(x, y, z)
}

// Join connects to an offline-mode server. Call Run next.
func Join(ctx context.Context, addr, name string) (*Session, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	client := bot.NewClient()
	client.Auth.Name = name
	id := offline.NameToUUID(name)
	client.Auth.UUID = hex.EncodeToString(id[:])

	s := newSession(nil, world.New(-64))
	basicPlayer := basic.NewPlayer(client, basic.DefaultSettings, basic.EventsListener{})
	s.client, s.basicPlayer = client, basicPlayer
	s.attach(client)
	if err := client.JoinServerWithOptions(addr, bot.JoinOptions{Context: ctx}); err != nil {
		if client.Conn != nil {
			_ = client.Close()
		}
		return nil, err
	}
	s.mu.Lock()
	s.out = client.Conn
	s.mu.Unlock()
	return s, nil
}

// Run plays 20 ticks a second, asking keys before each one, until ctx ends (nil) or the connection does (the reason).
func (s *Session) Run(ctx context.Context, keys func(Status) Keys) (runErr error) {
	if s.client == nil {
		return fmt.Errorf("player: session is not connected")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	done := make(chan error, 1)
	var game sync.WaitGroup
	game.Add(1)
	go func() {
		defer game.Done()
		done <- s.client.HandleGame()
	}()
	defer func() {
		s.mu.Lock()
		s.alive = false
		s.disconnected = true
		if s.op != nil {
			s.finishOpLocked(fmt.Errorf("connection closed"))
		}
		s.mu.Unlock()
		_ = s.client.Close()
		game.Wait()
	}()

	next := time.Now()
	for {
		ready, err := waitForTick(ctx, next, done)
		if err != nil {
			return err
		}
		if !ready {
			return nil
		}
		select {
		case err := <-done:
			if err == nil {
				err = io.EOF
			}
			return err
		default:
		}
		status := s.Status()
		var k Keys
		if keys != nil {
			k = keys(status)
		}
		if err := s.Tick(k); err != nil {
			return err
		}
		next = next.Add(50 * time.Millisecond)
		if time.Since(next) > 500*time.Millisecond {
			next = time.Now()
		}
	}
}

func waitForTick(ctx context.Context, next time.Time, done <-chan error) (bool, error) {
	delay := time.Until(next)
	if delay <= 0 {
		return true, nil
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false, nil
	case err := <-done:
		if err == nil {
			err = io.EOF
		}
		return false, err
	case <-timer.C:
		return true, nil
	}
}
