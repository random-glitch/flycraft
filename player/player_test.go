package player

import (
	"math"
	"sync"
	"testing"

	"github.com/Tnze/go-mc/data/packetid"
	"github.com/Tnze/go-mc/level"
	"github.com/Tnze/go-mc/level/block"
	pk "github.com/Tnze/go-mc/net/packet"

	"github.com/random-glitch/flycraft/body"
	"github.com/random-glitch/flycraft/world"
)

const me = 77

type wire struct{ sent []pk.Packet }

func (w *wire) WritePacket(p pk.Packet) error { w.sent = append(w.sent, p); return nil }

// take returns the packets sent since the last call.
func (w *wire) take() []pk.Packet { s := w.sent; w.sent = nil; return s }

func ids(ps []pk.Packet) (out []packetid.ServerboundPacketID) {
	for _, p := range ps {
		out = append(out, packetid.ServerboundPacketID(p.ID))
	}
	return
}

func wantIDs(t *testing.T, got []pk.Packet, want ...packetid.ServerboundPacketID) {
	t.Helper()
	g := ids(got)
	if len(g) != len(want) {
		t.Fatalf("sent %v, want %v", g, want)
	}
	for i := range want {
		if g[i] != want[i] {
			t.Fatalf("sent %v, want %v", g, want)
		}
	}
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// floor is stone at y=63 over columns -2..1, so feet stand at 64.
func floor() *world.World {
	w := world.New(-64)
	for x := -2; x < 2; x++ {
		for z := -2; z < 2; z++ {
			w.SetColumn(x, z, level.EmptyChunk(24))
			for i := 0; i < 256; i++ {
				w.SetState(x*16+i%16, 63, z*16+i/16, int(block.ToStateID[block.Stone{}]))
			}
		}
	}
	return w
}

func teleport(x, y, z float64, yaw, pitch float32, flags int8, id int32) pk.Packet {
	return pk.Marshal(packetid.ClientboundPlayerPosition, pk.Double(x), pk.Double(y), pk.Double(z),
		pk.Float(yaw), pk.Float(pitch), pk.Byte(flags), pk.VarInt(id))
}

// standing is a player who has settled on the floor at 0.5, 64, 0.5 with nothing left unsent.
func standing(t *testing.T) (*Session, *wire) {
	t.Helper()
	out := &wire{}
	s := newSession(out, floor())
	check(t, s.spawn(me, -64, 384))
	// spawn empties the world, as a real respawn does, so the floor has to go in again.
	refill(s)
	check(t, s.handle(teleport(0.5, 64, 0.5, 0, 0, 0, 1)))
	out.take()
	check(t, s.Tick(Keys{}))
	wantIDs(t, out.take(), packetid.ServerboundMovePlayerStatusOnly)
	return s, out
}

func refill(s *Session) {
	for x := -2; x < 2; x++ {
		for z := -2; z < 2; z++ {
			s.world.SetColumn(x, z, level.EmptyChunk(24))
			for i := 0; i < 256; i++ {
				s.world.SetState(x*16+i%16, 63, z*16+i/16, int(block.ToStateID[block.Stone{}]))
			}
		}
	}
}

func TestPlacedByServer(t *testing.T) {
	out := &wire{}
	s := newSession(out, world.New(-64))
	check(t, s.spawn(me, -64, 384))
	check(t, s.Tick(Keys{}))
	wantIDs(t, out.take()) // nothing before the server has placed us

	check(t, s.handle(teleport(3.5, 70, -4.5, 90, 10, 0, 5)))
	got := out.take()
	wantIDs(t, got, packetid.ServerboundAcceptTeleportation, packetid.ServerboundMovePlayerPosRot)
	var id pk.VarInt
	check(t, got[0].Scan(&id))
	var x, y, z pk.Double
	var yaw, pitch pk.Float
	var ground pk.Boolean
	check(t, got[1].Scan(&x, &y, &z, &yaw, &pitch, &ground))
	if id != 5 || x != 3.5 || y != 70 || z != -4.5 || yaw != 90 || pitch != 10 || bool(ground) {
		t.Fatalf("answered id %d at %v %v %v yaw %v pitch %v ground %v", id, x, y, z, yaw, pitch, ground)
	}

	check(t, s.Tick(Keys{}))
	wantIDs(t, out.take()) // the column under us is not loaded
	if st := s.Status(); st.Ready || st.Ticks != 0 || st.Corrections != 0 {
		t.Fatalf("status %+v", st)
	}
	refill(s)
	check(t, s.Tick(Keys{}))
	if st := s.Status(); !st.Ready || st.Ticks != 1 {
		t.Fatalf("status %+v", st)
	}
}

func TestCorrections(t *testing.T) {
	s, _ := standing(t)
	check(t, s.handle(pk.Marshal(packetid.ClientboundSetEntityMotion, pk.VarInt(me), pk.Short(800), pk.Short(1600), pk.Short(-800))))
	// x and yaw are relative, the rest absolute. A relative axis keeps its speed, an absolute one loses it.
	check(t, s.handle(teleport(2, 65, 3, 15, 0, 1|8, 2)))
	st := s.Status()
	if st.Pos != [3]float64{2.5, 65, 3} || st.Vel != [3]float64{0.1, 0, 0} || st.Corrections != 1 {
		t.Fatalf("status %+v", st)
	}
	check(t, s.spawn(me, -64, 384))
	refill(s)
	check(t, s.handle(teleport(0.5, 64, 0.5, 0, 0, 0, 3)))
	if c := s.Status().Corrections; c != 1 {
		t.Fatalf("the placing after a respawn was counted: %d", c)
	}
}

func TestStandingStill(t *testing.T) {
	s, out := standing(t)
	for i := 0; i < 100; i++ {
		check(t, s.Tick(Keys{}))
	}
	got := out.take()
	if len(got) != 5 {
		t.Fatalf("sent %v, want one position every 20 ticks", ids(got))
	}
	for _, p := range got {
		wantIDs(t, []pk.Packet{p}, packetid.ServerboundMovePlayerPos)
	}
}

func TestTurning(t *testing.T) {
	s, out := standing(t)
	k := Keys{Pitch: 30}
	k.Yaw = 45
	check(t, s.Tick(k))
	got := out.take()
	wantIDs(t, got, packetid.ServerboundMovePlayerRot)
	var yaw, pitch pk.Float
	var ground pk.Boolean
	check(t, got[0].Scan(&yaw, &pitch, &ground))
	if yaw != 45 || pitch != 30 || !bool(ground) {
		t.Fatalf("yaw %v pitch %v ground %v", yaw, pitch, ground)
	}
	k.Yaw, k.Forward = 50, 1
	check(t, s.Tick(k))
	wantIDs(t, out.take(), packetid.ServerboundMovePlayerPosRot)
	check(t, s.Tick(k))
	wantIDs(t, out.take(), packetid.ServerboundMovePlayerPos)
}

func TestWalkMatchesBody(t *testing.T) {
	s, out := standing(t)
	m := body.Mover{Pos: [3]float64{0.5, 64, 0.5}, OnGround: true}
	m.Vel = s.Status().Vel
	for i := 0; i < 60; i++ {
		k := Keys{Input: body.Input{Forward: 1, Jump: i%15 == 0, Sprint: i > 20, Yaw: -30}}
		check(t, s.Tick(k))
		m.Tick(s.world, k.Input)
		got := out.take()
		if len(got) == 0 {
			t.Fatalf("tick %d sent nothing", i)
		}
		if i == 21 {
			wantIDs(t, got[:1], packetid.ServerboundPlayerCommand)
			var id, action, data pk.VarInt
			check(t, got[0].Scan(&id, &action, &data))
			if id != me || action != 3 || data != 0 {
				t.Fatalf("start sprint sent %d %d %d", id, action, data)
			}
		} else if len(got) != 1 {
			t.Fatalf("tick %d sent %v", i, ids(got))
		}
		var x, y, z pk.Double
		check(t, got[len(got)-1].Scan(&x, &y, &z))
		if p := [3]float64{float64(x), float64(y), float64(z)}; p != m.Pos || p != s.Status().Pos {
			t.Fatalf("tick %d sent %v, body says %v, status %v", i, p, m.Pos, s.Status().Pos)
		}
	}
	check(t, s.Tick(Keys{Input: body.Input{Yaw: -30}}))
	got := out.take()
	var id, action, data pk.VarInt
	wantIDs(t, got[:1], packetid.ServerboundPlayerCommand)
	check(t, got[0].Scan(&id, &action, &data))
	if action != 4 {
		t.Fatalf("stop sprint sent action %d", action)
	}
}

func TestPushed(t *testing.T) {
	s, _ := standing(t)
	motion := func(id int32) pk.Packet {
		return pk.Marshal(packetid.ClientboundSetEntityMotion, pk.VarInt(id), pk.Short(4000), pk.Short(3200), pk.Short(-8000))
	}
	before := s.Status().Vel
	check(t, s.handle(motion(me+1)))
	if v := s.Status().Vel; v != before {
		t.Fatalf("another entity's motion moved us: %v", v)
	}
	check(t, s.handle(motion(me)))
	if v := s.Status().Vel; v != [3]float64{0.5, 0.4, -1} {
		t.Fatalf("velocity %v", v)
	}
	// An explosion that breaks one block. Its push is added to the velocity. More fields follow in the real packet.
	check(t, s.handle(pk.Marshal(packetid.ClientboundExplode, pk.Double(0), pk.Double(64), pk.Double(0), pk.Float(3),
		pk.VarInt(1), pk.Byte(0), pk.Byte(-1), pk.Byte(0), pk.Float(0.25), pk.Float(0.5), pk.Float(1), pk.VarInt(1))))
	if v := s.Status().Vel; math.Abs(v[0]-0.75)+math.Abs(v[1]-0.9)+math.Abs(v[2]) > 1e-6 {
		t.Fatalf("velocity after explosion %v", v)
	}
}

func TestBlocksChange(t *testing.T) {
	s, _ := standing(t)
	stone := int(block.ToStateID[block.Stone{}])
	check(t, s.handle(pk.Marshal(packetid.ClientboundBlockUpdate, pk.Position{X: -5, Y: 70, Z: 9}, pk.VarInt(stone))))
	if got, _ := s.world.State(-5, 70, 9); got != stone {
		t.Fatalf("block update gave %d", got)
	}
	// Section -1, 4, 1 is blocks -16..-1, 64..79, 16..31.
	x, y, z := int64(-1), int64(4), int64(1)
	section := x&0x3FFFFF<<42 | z&0x3FFFFF<<20 | y&0xFFFFF
	change := func(x, y, z, state int) pk.VarLong { return pk.VarLong(state<<12 | x<<8 | z<<4 | y) }
	check(t, s.handle(pk.Marshal(packetid.ClientboundSectionBlocksUpdate, pk.Long(section), pk.VarInt(2),
		change(15, 2, 3, stone), change(0, 15, 15, stone))))
	for _, at := range [][3]int{{-1, 66, 19}, {-16, 79, 31}} {
		if got, _ := s.world.State(at[0], at[1], at[2]); got != stone {
			t.Fatalf("section update at %v gave %d", at, got)
		}
	}
	// This packet has z before x.
	check(t, s.handle(pk.Marshal(packetid.ClientboundForgetLevelChunk, pk.Int(1), pk.Int(-2))))
	if _, ok := s.world.State(-32, 64, 16); ok {
		t.Fatal("column -2, 1 is still loaded")
	}
	if _, ok := s.world.State(16, 64, -32); !ok {
		t.Fatal("column 1, -2 was dropped instead")
	}
}

func TestChunkBatch(t *testing.T) {
	s, out := standing(t)
	check(t, s.handle(pk.Marshal(packetid.ClientboundChunkBatchFinished, pk.VarInt(9))))
	got := out.take()
	wantIDs(t, got, packetid.ServerboundChunkBatchReceived)
	var rate pk.Float
	check(t, got[0].Scan(&rate))
	if rate < 1 || rate > 64 {
		t.Fatalf("asked for %v chunks per tick", rate)
	}
}

func TestDeath(t *testing.T) {
	s, out := standing(t)
	health := func(h float32, food int32) pk.Packet {
		return pk.Marshal(packetid.ClientboundSetHealth, pk.Float(h), pk.VarInt(food), pk.Float(1))
	}
	check(t, s.handle(health(12.5, 7)))
	if st := s.Status(); st.Health != 12.5 || st.Food != 7 || st.Deaths != 0 {
		t.Fatalf("status %+v", st)
	}
	check(t, s.handle(health(0, 7)))
	check(t, s.handle(health(0, 7))) // the server may say so twice
	got := out.take()
	wantIDs(t, got, packetid.ServerboundClientCommand)
	var action pk.VarInt
	check(t, got[0].Scan(&action))
	check(t, s.Tick(Keys{Input: body.Input{Forward: 1}}))
	if st := s.Status(); action != 0 || st.Deaths != 1 || st.Ready || len(out.take()) != 0 {
		t.Fatalf("action %d, status %+v", action, st)
	}
}

func TestServerAndTicksTogether(t *testing.T) {
	s, _ := standing(t)
	stone := int(block.ToStateID[block.Stone{}])
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			if err := s.handle(pk.Marshal(packetid.ClientboundBlockUpdate, pk.Position{X: i % 16, Y: 80, Z: 3}, pk.VarInt(stone))); err != nil {
				t.Error(err)
			}
			if err := s.handle(teleport(0.5, 64, 0.5, 0, 0, 0, int32(i))); err != nil {
				t.Error(err)
			}
		}
	}()
	for i := 0; i < 500; i++ {
		if err := s.Tick(Keys{Input: body.Input{Forward: 1}}); err != nil {
			t.Error(err)
		}
		_ = s.Status()
	}
	wg.Wait()
}
