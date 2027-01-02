package player

import (
	"bytes"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/Tnze/go-mc/chat"
	"github.com/Tnze/go-mc/data/packetid"
	pk "github.com/Tnze/go-mc/net/packet"
)

// chanWire is a sender that hands packets to a channel, so a test can drive
// the session from one goroutine while the player acts from another.
type chanWire struct{ sent chan pk.Packet }

func (w *chanWire) WritePacket(p pk.Packet) error { w.sent <- p; return nil }

func placedChan(t *testing.T) (*Session, *chanWire) {
	t.Helper()
	cw := &chanWire{sent: make(chan pk.Packet, 64)}
	s := newSession(cw, floor())
	check(t, s.spawn(me, -64, 384))
	refill(s)
	check(t, s.handle(teleport(0.5, 64, 0.5, 0, 0, 0, 1)))
	check(t, s.Tick(Keys{}))
	drainAll(cw)
	return s, cw
}

// drainAll takes every packet sent so far.
func drainAll(cw *chanWire) []pk.Packet {
	var out []pk.Packet
	for {
		select {
		case p := <-cw.sent:
			out = append(out, p)
		default:
			return out
		}
	}
}

func blockUpdate(x, y, z, state int) pk.Packet {
	return pk.Marshal(packetid.ClientboundBlockUpdate,
		pk.Position{X: x, Y: y, Z: z}, pk.VarInt(state))
}

func sectionUpdate(x, y, z, state int) pk.Packet {
	sectionX, sectionY, sectionZ := x>>4, y>>4, z>>4
	packed := int64(sectionX&0x3fffff)<<42 | int64(sectionZ&0x3fffff)<<20 | int64(sectionY&0xfffff)
	change := int64(state<<12 | (x&15)<<8 | (z&15)<<4 | (y & 15))
	return pk.Marshal(packetid.ClientboundSectionBlocksUpdate, pk.Long(packed), pk.VarInt(1), pk.VarLong(change))
}

func addEntity(id, kind int32, x, y, z float64, vx, vy, vz int16) pk.Packet {
	return pk.Marshal(packetid.ClientboundAddEntity, pk.VarInt(id), pk.UUID{}, pk.VarInt(kind),
		pk.Double(x), pk.Double(y), pk.Double(z), pk.Byte(0), pk.Byte(0), pk.Byte(0), pk.VarInt(0),
		pk.Short(vx), pk.Short(vy), pk.Short(vz))
}

// setEntityDataItem is a SetEntityData holding one dropped item.
func setEntityDataItem(id int32, it *Item) pk.Packet {
	var pb pk.Builder
	pb.WriteField(pk.VarInt(id))
	pb.WriteField(pk.Byte(8))
	pb.WriteField(pk.VarInt(7))
	pb.WriteField(it)
	pb.WriteField(pk.Byte(-1))
	return pb.Packet(int32(packetid.ClientboundSetEntityData))
}

type scannedClick struct {
	windowID int
	stateID  int32
	slot     int16
	button   byte
	mode     int32
	carried  Item
	changed  map[int16]Item
}

func scanClick(t *testing.T, got pk.Packet) scannedClick {
	t.Helper()
	if packetid.ServerboundPacketID(got.ID) != packetid.ServerboundContainerClick {
		t.Fatalf("packet %v, want ContainerClick", ids([]pk.Packet{got}))
	}
	r := bytes.NewReader(got.Data)
	read := func(field pk.FieldDecoder) {
		t.Helper()
		if _, err := field.ReadFrom(r); err != nil {
			t.Fatalf("decode click: %v", err)
		}
	}
	var wid pk.Byte
	var stateID pk.VarInt
	var sl pk.Short
	var button pk.Byte
	var md pk.VarInt
	var count pk.VarInt
	read(&wid)
	read(&stateID)
	read(&sl)
	read(&button)
	read(&md)
	read(&count)
	if count < 0 {
		t.Fatalf("negative changed-slot count %d", count)
	}
	changed := make(map[int16]Item)
	for i := int32(0); i < int32(count); i++ {
		var location pk.Short
		var item Item
		read(&location)
		read(&item)
		changed[int16(location)] = item
	}
	var carried Item
	read(&carried)
	if r.Len() != 0 {
		t.Fatalf("click has %d trailing bytes", r.Len())
	}
	return scannedClick{windowID: int(wid), stateID: int32(stateID), slot: int16(sl), button: byte(button), mode: int32(md), carried: carried, changed: changed}
}

func sessionContent(s *Session, windowID int) pk.Packet {
	s.mu.Lock()
	defer s.mu.Unlock()
	items := make([]Item, 46)
	put := func(slot int16, it *Item) {
		if it != nil {
			items[int(slot)] = *it
		}
	}
	put(0, s.result)
	gridSize := 4
	if windowID != 0 {
		gridSize = 9
	}
	for i := 0; i < gridSize; i++ {
		put(int16(i+1), s.grid[i])
	}
	limit := localSlotCount
	if windowID != 0 {
		limit = localMainMax + 1
	}
	for local := 0; local < limit; local++ {
		put(inventoryWindowSlot(windowID, local), s.inventory[local])
	}
	return setContentState(windowID, items, s.cursor, s.windowState+1)
}

func checkSyncClick(t *testing.T, sync scannedClick, windowID int) {
	t.Helper()
	if sync.windowID != windowID || sync.stateID != -1 || sync.slot != -999 || sync.button != 2 || sync.mode != 5 || len(sync.changed) != 0 {
		t.Fatalf("sync click %+v, want window %d state -1 slot -999 button 2 mode 5", sync, windowID)
	}
}

func nextClick(t *testing.T, s *Session, cw *chanWire) scannedClick {
	t.Helper()
	normal := scanClick(t, <-cw.sent)
	sync := scanClick(t, <-cw.sent)
	checkSyncClick(t, sync, normal.windowID)
	check(t, s.handle(sessionContent(s, normal.windowID)))
	return normal
}

func checkClickMeta(t *testing.T, got scannedClick, windowID int, slot int16, button byte, mode int32) {
	t.Helper()
	if got.windowID != windowID || got.slot != slot || got.button != button || got.mode != mode {
		t.Fatalf("click window %d slot %d button %d mode %d, want %d %d %d %d", got.windowID, got.slot, got.button, got.mode, windowID, slot, button, mode)
	}
}

func checkStack(t *testing.T, got Item, name string, count int) {
	t.Helper()
	if name == "" {
		if got.Present() {
			t.Fatalf("stack %v, want empty", got)
		}
		return
	}
	if !got.Present() || got.Name() != name || got.Count != count {
		t.Fatalf("stack %v, want %s x%d", got, name, count)
	}
}

func setSlot(windowID int, slot int16, it *Item) pk.Packet {
	var item Item
	if it != nil {
		item = *it
	}
	return pk.Marshal(packetid.ClientboundContainerSetSlot, pk.Byte(windowID), pk.VarInt(0), pk.Short(slot), &item)
}

func setContent(windowID int, items []Item, carried *Item) pk.Packet {
	return setContentState(windowID, items, carried, 0)
}

func setContentState(windowID int, items []Item, carried *Item, state int32) pk.Packet {
	var c Item
	if carried != nil {
		c = *carried
	}
	return pk.Marshal(packetid.ClientboundContainerSetContent, pk.Byte(windowID), pk.VarInt(state), pk.Array(&items), &c)
}

func setSlotState(s *Session, windowID int, slot int16, it *Item) pk.Packet {
	s.mu.Lock()
	state := s.windowState + 1
	s.mu.Unlock()
	var item Item
	if it != nil {
		item = *it
	}
	return pk.Marshal(packetid.ClientboundContainerSetSlot, pk.Byte(windowID), pk.VarInt(state), pk.Short(slot), &item)
}

func foodItem(id int32, count int, nutrition int32, alwaysEat bool) *Item {
	return &Item{ID: id, Count: count, components: []componentData{{
		id: 20,
		v: foodComponent{
			Nutrition:    pk.VarInt(nutrition),
			Saturation:   pk.Float(0.6),
			CanAlwaysEat: pk.Boolean(alwaysEat),
			EatSeconds:   pk.Float(1.6),
			ConvertsTo:   Item{},
			Effects:      []foodEffect{},
		},
	}}}
}

// wantOne finds the one packet of the given serverbound ID among got.
func wantOne(t *testing.T, got []pk.Packet, id packetid.ServerboundPacketID) pk.Packet {
	t.Helper()
	var found []pk.Packet
	for _, p := range got {
		if packetid.ServerboundPacketID(p.ID) == id {
			found = append(found, p)
		}
	}
	if len(found) != 1 {
		t.Fatalf("sent %d %v, want exactly one %v", len(found), ids(got), id)
	}
	return found[0]
}

func waitOp(t *testing.T, op *Op) error {
	t.Helper()
	select {
	case <-op.done:
		return op.err
	case <-time.After(time.Second):
		t.Fatal("order did not finish")
		return nil
	}
}

// actionStatus reads the status of a PlayerAction packet.
func actionStatus(t *testing.T, p pk.Packet) (status pk.VarInt, pos pk.Position, face pk.Byte, seq pk.VarInt) {
	t.Helper()
	check(t, p.Scan(&status, &pos, &face, &seq))
	return status, pos, face, seq
}

func TestDigDirtByHand(t *testing.T) {
	s, cw := placedChan(t)
	s.world.SetState(1, 63, 0, blockByName["dirt"])
	op, err := s.Dig([3]int{1, 63, 0}, 5)
	check(t, err)

	got := drainAll(cw)
	p := wantOne(t, got, packetid.ServerboundPlayerAction)
	status, pos, face, _ := actionStatus(t, p)
	if status != 0 || pos.X != 1 || pos.Y != 63 || pos.Z != 0 || face != 5 {
		t.Fatalf("start digging: status %d at %v face %d", status, pos, face)
	}

	// Dirt with the hand takes 16 ticks: 1/0.5/30 accumulates to
	// 0.9999999999999999 after 15, the same way the server does it. The
	// first tick also turns to face the block, so only look for the stop.
	for i := 0; i < 15; i++ {
		check(t, s.Tick(Keys{}))
		for _, p := range drainAll(cw) {
			if packetid.ServerboundPacketID(p.ID) == packetid.ServerboundPlayerAction {
				if status, _, _, _ := actionStatus(t, p); status == 2 {
					t.Fatalf("stop digging on tick %d, want 16", i+1)
				}
			}
		}
	}
	check(t, s.Tick(Keys{}))
	p = wantOne(t, drainAll(cw), packetid.ServerboundPlayerAction)
	status, pos, face, _ = actionStatus(t, p)
	if status != 2 || pos.X != 1 || pos.Y != 63 || pos.Z != 0 || face != 5 {
		t.Fatalf("stop digging: status %d at %v face %d", status, pos, face)
	}

	// The op finishes when the server reports the block changed.
	check(t, s.handle(blockUpdate(1, 63, 0, 0)))
	if err := op.Wait(); err != nil {
		t.Fatal(err)
	}
}

func TestDigStoneWithPickaxe(t *testing.T) {
	s, cw := placedChan(t)
	items := make([]Item, 46)
	items[36] = Item{ID: itemByName["wooden_pickaxe"], Count: 1}
	check(t, s.handle(setContent(0, items, nil)))
	s.world.SetState(1, 63, 0, blockByName["stone"])
	op, err := s.Dig([3]int{1, 63, 0}, 5)
	check(t, err)
	drainAll(cw)

	// A wooden pickaxe on stone takes 23 ticks.
	for i := 0; i < 22; i++ {
		check(t, s.Tick(Keys{}))
		for _, p := range drainAll(cw) {
			if packetid.ServerboundPacketID(p.ID) == packetid.ServerboundPlayerAction {
				if status, _, _, _ := actionStatus(t, p); status == 2 {
					t.Fatalf("stop digging on tick %d, want 23", i+1)
				}
			}
		}
	}
	check(t, s.Tick(Keys{}))
	p := wantOne(t, drainAll(cw), packetid.ServerboundPlayerAction)
	if status, _, _, _ := actionStatus(t, p); status != 2 {
		t.Fatalf("status %d, want 2", status)
	}
	check(t, s.handle(blockUpdate(1, 63, 0, blockByName["cobblestone"])))
	if err := op.Wait(); err != nil {
		t.Fatal(err)
	}
}

func TestHitWaitsForCooldown(t *testing.T) {
	s, cw := placedChan(t)
	check(t, s.handle(addEntity(42, 9, 2.5, 64, 0.5, 0, 0, 0)))
	op, err := s.Hit(42)
	check(t, err)
	check(t, s.Tick(Keys{}))
	got := drainAll(cw)
	p := wantOne(t, got, packetid.ServerboundInteract)
	var id, typ pk.VarInt
	var sneaking pk.Boolean
	check(t, p.Scan(&id, &typ, &sneaking))
	if id != 42 || typ != 1 || sneaking {
		t.Fatalf("interact: id %d type %d sneaking %v", id, typ, sneaking)
	}
	swings := 0
	for _, p := range got {
		if packetid.ServerboundPacketID(p.ID) == packetid.ServerboundSwing {
			swings++
		}
	}
	if swings != 1 {
		t.Fatalf("sent %v, want exactly one Swing", ids(got))
	}
	if err := op.Wait(); err != nil {
		t.Fatal(err)
	}

	// The hand recharges in 5 ticks, so the next hit waits.
	op, err = s.Hit(42)
	check(t, err)
	for i := 0; i < 4; i++ {
		check(t, s.Tick(Keys{}))
		if got := drainAll(cw); len(got) != 0 {
			t.Fatalf("hit sent on tick %d, want 5", i+1)
		}
	}
	check(t, s.Tick(Keys{}))
	wantOne(t, drainAll(cw), packetid.ServerboundInteract)
	if err := op.Wait(); err != nil {
		t.Fatal(err)
	}
}

func TestSwordHitWaitsForCooldown(t *testing.T) {
	s, cw := placedChan(t)
	items := make([]Item, 46)
	items[36] = Item{ID: itemByName["wooden_sword"], Count: 1}
	check(t, s.handle(setContent(0, items, nil)))
	check(t, s.handle(addEntity(42, 9, 2.5, 64, 0.5, 0, 0, 0)))
	op, err := s.Hit(42)
	check(t, err)
	check(t, s.Tick(Keys{}))
	drainAll(cw)
	if err := waitOp(t, op); err != nil {
		t.Fatal(err)
	}
	op, err = s.Hit(42)
	check(t, err)
	for i := 0; i < 12; i++ {
		check(t, s.Tick(Keys{}))
		for _, p := range drainAll(cw) {
			if packetid.ServerboundPacketID(p.ID) == packetid.ServerboundInteract {
				t.Fatalf("sword hit sent on tick %d, want 13", i+1)
			}
		}
	}
	check(t, s.Tick(Keys{}))
	wantOne(t, drainAll(cw), packetid.ServerboundInteract)
	if err := waitOp(t, op); err != nil {
		t.Fatal(err)
	}
}

func TestEat(t *testing.T) {
	s, cw := placedChan(t)
	items := make([]Item, 46)
	items[36] = *foodItem(itemByName["bread"], 1, 5, false)
	check(t, s.handle(setContent(0, items, nil)))
	check(t, s.handle(pk.Marshal(packetid.ClientboundSetHealth, pk.Float(20), pk.VarInt(10), pk.Float(0))))

	op, err := s.Eat()
	check(t, err)
	got := drainAll(cw)
	if len(got) != 2 || packetid.ServerboundPacketID(got[0].ID) != packetid.ServerboundSwing ||
		packetid.ServerboundPacketID(got[1].ID) != packetid.ServerboundUseItem {
		t.Fatalf("sent %v, want Swing then UseItem", ids(got))
	}
	check(t, s.handle(setSlot(0, 36, nil)))
	if err := op.Wait(); err != nil {
		t.Fatal(err)
	}
}

func TestEatErrors(t *testing.T) {
	s, _ := placedChan(t)
	items := make([]Item, 46)
	items[36] = Item{ID: itemByName["dirt"], Count: 1}
	check(t, s.handle(setContent(0, items, nil)))
	if _, err := s.Eat(); err == nil {
		t.Fatal("dirt is not food")
	}
	items[36] = *foodItem(itemByName["bread"], 1, 5, false)
	check(t, s.handle(setContent(0, items, nil)))
	check(t, s.handle(pk.Marshal(packetid.ClientboundSetHealth, pk.Float(20), pk.VarInt(20), pk.Float(0))))
	if _, err := s.Eat(); err == nil {
		t.Fatal("a full player cannot eat")
	}
}

func TestPlace(t *testing.T) {
	s, cw := placedChan(t)
	items := make([]Item, 46)
	items[36] = Item{ID: itemByName["dirt"], Count: 3}
	check(t, s.handle(setContent(0, items, nil)))

	op, err := s.Place([3]int{0, 63, 0}, 1)
	check(t, err)
	got := drainAll(cw)
	p := wantOne(t, got, packetid.ServerboundUseItemOn)
	var hand pk.VarInt
	var pos pk.Position
	var face pk.VarInt
	var cursorX, cursorY, cursorZ pk.Float
	var inside pk.Boolean
	var seq pk.VarInt
	check(t, p.Scan(&hand, &pos, &face, &cursorX, &cursorY, &cursorZ, &inside, &seq))
	if hand != 0 || pos.X != 0 || pos.Y != 63 || pos.Z != 0 || face != 1 || inside {
		t.Fatalf("use item on: hand %d at %v face %d inside %v", hand, pos, face, inside)
	}
	check(t, s.handle(blockUpdate(0, 64, 0, blockByName["dirt"])))
	if err := op.Wait(); err != nil {
		t.Fatal(err)
	}

	// An ack with no change means the block did not place.
	op, err = s.Place([3]int{1, 63, 0}, 1)
	check(t, err)
	p = wantOne(t, drainAll(cw), packetid.ServerboundUseItemOn)
	check(t, p.Scan(&hand, &pos, &face, &cursorX, &cursorY, &cursorZ, &inside, &seq))
	check(t, s.handle(pk.Marshal(packetid.ClientboundBlockChangedAck, pk.VarInt(seq))))
	if err := op.Wait(); err == nil {
		t.Fatal("expected an error when the block did not place")
	}
}

func TestDeathFailsEveryOrder(t *testing.T) {
	for _, kind := range []opKind{opDig, opHit, opEat, opPlace} {
		s, cw := placedChan(t)
		op := &Op{done: make(chan struct{}), s: s}
		s.mu.Lock()
		s.op = &activeOp{op: op, kind: kind}
		s.mu.Unlock()
		check(t, s.handle(pk.Marshal(packetid.ClientboundSetHealth, pk.Float(0), pk.VarInt(20), pk.Float(0))))
		if err := waitOp(t, op); err == nil {
			t.Fatalf("order kind %d finished without an error", kind)
		}
		drainAll(cw)
	}
}

func TestSectionUpdateCompletesDig(t *testing.T) {
	s, cw := placedChan(t)
	s.world.SetState(1, 63, 0, blockByName["dirt"])
	op, err := s.Dig([3]int{1, 63, 0}, 5)
	check(t, err)
	drainAll(cw)
	s.mu.Lock()
	s.op.waiting = true
	s.mu.Unlock()
	check(t, s.handle(sectionUpdate(1, 63, 0, 0)))
	if err := waitOp(t, op); err != nil {
		t.Fatal(err)
	}
}

func TestSectionUpdateCompletesPlace(t *testing.T) {
	s, cw := placedChan(t)
	items := make([]Item, 46)
	items[36] = Item{ID: itemByName["dirt"], Count: 1}
	check(t, s.handle(setContent(0, items, nil)))
	op, err := s.Place([3]int{0, 63, 0}, 1)
	check(t, err)
	drainAll(cw)
	check(t, s.handle(sectionUpdate(0, 64, 0, blockByName["dirt"])))
	if err := waitOp(t, op); err != nil {
		t.Fatal(err)
	}
}

func TestDigConfirmationTimeout(t *testing.T) {
	s, cw := placedChan(t)
	s.world.SetState(1, 63, 0, blockByName["dirt"])
	op, err := s.Dig([3]int{1, 63, 0}, 5)
	check(t, err)
	drainAll(cw)
	s.mu.Lock()
	s.op.waiting = true
	s.op.deadline = time.Now().Add(-time.Second)
	s.mu.Unlock()
	check(t, s.Tick(Keys{}))
	if err := waitOp(t, op); err == nil {
		t.Fatal("dig finished without a server confirmation")
	}
}

func TestEatConfirmationTimeout(t *testing.T) {
	s, cw := placedChan(t)
	items := make([]Item, 46)
	items[36] = *foodItem(itemByName["bread"], 1, 5, false)
	check(t, s.handle(setContent(0, items, nil)))
	check(t, s.handle(pk.Marshal(packetid.ClientboundSetHealth, pk.Float(20), pk.VarInt(10), pk.Float(0))))
	op, err := s.Eat()
	check(t, err)
	drainAll(cw)
	s.mu.Lock()
	s.op.deadline = time.Now().Add(-time.Second)
	s.mu.Unlock()
	check(t, s.Tick(Keys{}))
	if err := waitOp(t, op); err == nil {
		t.Fatal("eat finished without a server confirmation")
	}
}

func TestLookAt(t *testing.T) {
	s, cw := placedChan(t)
	s.LookAt([3]float64{2.5, 64.5, 0.5})
	check(t, s.Tick(Keys{}))
	p := wantOne(t, drainAll(cw), packetid.ServerboundMovePlayerRot)
	var yaw, pitch pk.Float
	var ground pk.Boolean
	check(t, p.Scan(&yaw, &pitch, &ground))
	// From the eye at 0.5, 65.62, 0.5 to 2.5, 64.5, 0.5: yaw -90, pitch +29.29.
	if math.Abs(float64(yaw)+90) > 0.01 || math.Abs(float64(pitch)-29.29) > 0.05 {
		t.Fatalf("yaw %v pitch %v, want -90 and 29.29", yaw, pitch)
	}
}

func TestEntities(t *testing.T) {
	s, _ := placedChan(t)
	check(t, s.handle(addEntity(42, 9, 2.5, 64, 0.5, 0, 0, 0)))
	es := s.Entities()
	if len(es) != 1 || es[0].ID != 42 || es[0].Kind != 9 || es[0].Pos != [3]float64{2.5, 64, 0.5} {
		t.Fatalf("entities %v", es)
	}

	check(t, s.handle(addEntity(43, 37, 1.5, 64, 1.5, 8000, 0, -8000)))
	check(t, s.handle(setEntityDataItem(43, &Item{ID: itemByName["dirt"], Count: 1})))
	for _, e := range s.Entities() {
		if e.ID == 43 {
			if e.Vel != [3]float64{1, 0, -1} || e.Item == nil || e.Item.Name() != "dirt" || e.Item.Count != 1 {
				t.Fatalf("dropped item entity %v", e)
			}
		}
	}

	check(t, s.handle(pk.Marshal(packetid.ClientboundMoveEntityPos, pk.VarInt(43), pk.Short(4096), pk.Short(0), pk.Short(0), pk.Boolean(false))))
	for _, e := range s.Entities() {
		if e.ID == 43 && e.Pos[0] != 2.5 {
			t.Fatalf("moved entity at %v, want x 2.5", e.Pos)
		}
	}

	ids := []pk.VarInt{43}
	check(t, s.handle(pk.Marshal(packetid.ClientboundRemoveEntities, pk.Array(&ids))))
	if len(s.Entities()) != 1 {
		t.Fatalf("entities %v, want only the cow", s.Entities())
	}
}

func TestHoldMovesToHotbar(t *testing.T) {
	s, cw := placedChan(t)
	items := make([]Item, 46)
	items[9] = Item{ID: itemByName["wooden_pickaxe"], Count: 1}
	check(t, s.handle(setContent(0, items, nil)))
	check(t, s.handle(pk.Marshal(packetid.ClientboundSetCarriedItem, pk.Byte(1))))

	errCh := make(chan error, 1)
	go func() { errCh <- s.Hold("wooden_pickaxe") }()

	click := nextClick(t, s, cw)
	checkClickMeta(t, click, 0, 9, 0, 0)
	checkStack(t, click.carried, "wooden_pickaxe", 1)
	checkStack(t, click.changed[9], "", 0)

	click = nextClick(t, s, cw)
	checkClickMeta(t, click, 0, 36, 0, 0)
	checkStack(t, click.carried, "", 0)
	checkStack(t, click.changed[36], "wooden_pickaxe", 1)

	got := <-cw.sent
	var selected pk.Short
	check(t, got.Scan(&selected))
	if packetid.ServerboundPacketID(got.ID) != packetid.ServerboundSetCarriedItem || selected != 0 {
		t.Fatalf("selected %v, want 0", selected)
	}
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
	if s.Hotbar() != 0 || s.HeldItem() == nil || s.HeldItem().Name() != "wooden_pickaxe" {
		t.Fatalf("hotbar %d held %v", s.Hotbar(), s.HeldItem())
	}
}

func TestCraftPlanks(t *testing.T) {
	s, cw := placedChan(t)
	items := make([]Item, 46)
	items[9] = Item{ID: itemByName["oak_log"], Count: 1}
	check(t, s.handle(setContent(0, items, nil)))

	errCh := make(chan error, 1)
	go func() { errCh <- s.Craft("oak_planks") }()

	click := nextClick(t, s, cw)
	checkClickMeta(t, click, 0, 9, 0, 0)
	checkStack(t, click.carried, "oak_log", 1)
	checkStack(t, click.changed[9], "", 0)

	click = nextClick(t, s, cw)
	checkClickMeta(t, click, 0, 1, 1, 0)
	checkStack(t, click.carried, "", 0)
	checkStack(t, click.changed[1], "oak_log", 1)

	check(t, s.handle(setSlotState(s, 0, 0, &Item{ID: itemByName["oak_planks"], Count: 4})))

	click = nextClick(t, s, cw)
	checkClickMeta(t, click, 0, 0, 0, 0)
	checkStack(t, click.carried, "oak_planks", 4)
	checkStack(t, click.changed[0], "", 0)

	click = nextClick(t, s, cw)
	checkClickMeta(t, click, 0, 9, 0, 0)
	checkStack(t, click.carried, "", 0)
	checkStack(t, click.changed[9], "oak_planks", 4)

	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
	if got := s.Inventory()[9]; got == nil || got.Name() != "oak_planks" || got.Count != 4 {
		t.Fatalf("inventory[9] %v, want oak_planks x4", got)
	}
}

func TestCraftWithTable(t *testing.T) {
	s, cw := placedChan(t)
	s.world.SetState(1, 63, 0, blockByName["crafting_table"])
	items := make([]Item, 46)
	items[9] = Item{ID: itemByName["oak_planks"], Count: 4}
	items[10] = Item{ID: itemByName["stick"], Count: 2}
	check(t, s.handle(setContent(0, items, nil)))

	errCh := make(chan error, 1)
	go func() { errCh <- s.CraftAt("wooden_pickaxe", [3]int{1, 63, 0}, 1) }()

	got := <-cw.sent
	var hand pk.VarInt
	var pos pk.Position
	var face pk.VarInt
	var cursorX, cursorY, cursorZ pk.Float
	var inside pk.Boolean
	var seq pk.VarInt
	check(t, got.Scan(&hand, &pos, &face, &cursorX, &cursorY, &cursorZ, &inside, &seq))
	if packetid.ServerboundPacketID(got.ID) != packetid.ServerboundUseItemOn || hand != 0 || pos.X != 1 || pos.Y != 63 || pos.Z != 0 || face != 1 || inside {
		t.Fatalf("open table: hand %d at %v face %d inside %v", hand, pos, face, inside)
	}
	check(t, s.handle(pk.Marshal(packetid.ClientboundOpenScreen, pk.VarInt(2), pk.VarInt(1), chat.Message{Text: "Crafting Table"})))
	tableItems := make([]Item, 46)
	tableItems[10] = Item{ID: itemByName["oak_planks"], Count: 4}
	tableItems[11] = Item{ID: itemByName["stick"], Count: 2}
	check(t, s.handle(setContent(2, tableItems, nil)))

	click := nextClick(t, s, cw)
	checkClickMeta(t, click, 2, 10, 0, 0)
	checkStack(t, click.carried, "oak_planks", 4)
	checkStack(t, click.changed[10], "", 0)

	for _, tc := range []struct {
		slot    int16
		carried int
	}{{1, 3}, {2, 2}, {3, 1}} {
		click = nextClick(t, s, cw)
		checkClickMeta(t, click, 2, tc.slot, 1, 0)
		checkStack(t, click.carried, "oak_planks", tc.carried)
		checkStack(t, click.changed[tc.slot], "oak_planks", 1)
	}

	click = nextClick(t, s, cw)
	checkClickMeta(t, click, 2, 11, 0, 0)
	checkStack(t, click.carried, "stick", 2)
	checkStack(t, click.changed[11], "oak_planks", 1)

	for _, tc := range []struct {
		slot    int16
		carried int
	}{{5, 1}, {8, 0}} {
		click = nextClick(t, s, cw)
		checkClickMeta(t, click, 2, tc.slot, 1, 0)
		if tc.carried == 0 {
			checkStack(t, click.carried, "", 0)
		} else {
			checkStack(t, click.carried, "stick", tc.carried)
		}
		checkStack(t, click.changed[tc.slot], "stick", 1)
	}

	check(t, s.handle(setSlotState(s, 2, 0, &Item{ID: itemByName["wooden_pickaxe"], Count: 1})))
	click = nextClick(t, s, cw)
	checkClickMeta(t, click, 2, 0, 0, 0)
	checkStack(t, click.carried, "wooden_pickaxe", 1)
	checkStack(t, click.changed[0], "", 0)

	click = nextClick(t, s, cw)
	checkClickMeta(t, click, 2, 10, 0, 0)
	checkStack(t, click.carried, "", 0)
	checkStack(t, click.changed[10], "wooden_pickaxe", 1)

	got = <-cw.sent
	var closed pk.Byte
	check(t, got.Scan(&closed))
	if packetid.ServerboundPacketID(got.ID) != packetid.ServerboundContainerClose || closed != 2 {
		t.Fatalf("close: window %d", closed)
	}

	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
	if got := s.Inventory()[9]; got == nil || got.Name() != "wooden_pickaxe" || got.Count != 1 {
		t.Fatalf("inventory[9] %v, want wooden_pickaxe", got)
	}
	if got := s.Inventory()[10]; got == nil || got.Name() != "oak_planks" || got.Count != 1 {
		t.Fatalf("inventory[10] %v, want the leftover plank", got)
	}
}

func TestRecipeFor(t *testing.T) {
	for _, tc := range []struct {
		name  string
		cells int
		count int
	}{
		{"oak_planks", 1, 4},
		{"spruce_planks", 1, 4},
		{"oak_slab", 3, 6},
		{"crafting_table", 4, 1},
		{"stick", 2, 4},
		{"torch", 2, 4},
		{"wooden_pickaxe", 5, 1},
		{"iron_axe", 5, 1},
		{"diamond_sword", 3, 1},
	} {
		r, err := recipeFor(tc.name)
		if err != nil {
			t.Fatalf("recipeFor(%s): %v", tc.name, err)
		}
		if len(r.cells) != tc.cells || r.count != tc.count {
			t.Fatalf("recipeFor(%s): %d cells x%d, want %d x%d", tc.name, len(r.cells), r.count, tc.cells, tc.count)
		}
	}
	slab, err := recipeFor("oak_slab")
	check(t, err)
	for _, cell := range slab.cells {
		if len(cell.need.names) != 1 || cell.need.names[0] != "oak_planks" {
			t.Fatalf("oak_slab accepts %v, want only oak_planks", cell.need.names)
		}
	}
	if _, err := recipeFor("bread"); err == nil {
		t.Fatal("bread has no recipe")
	}
	if _, err := recipeFor("netherite_hoe"); err == nil || !strings.Contains(err.Error(), "smithing") {
		t.Fatalf("netherite recipe error %v, want a smithing-table error", err)
	}
}

func TestToolRecipes(t *testing.T) {
	type wantedCell struct {
		row, col int
		material bool
	}
	materials := []struct {
		name  string
		names []string
	}{
		{"wooden", []string{"oak_planks", "spruce_planks", "birch_planks", "jungle_planks", "acacia_planks", "mangrove_planks", "cherry_planks", "bamboo_planks"}},
		{"stone", []string{"cobblestone", "cobbled_deepslate", "blackstone"}},
		{"iron", []string{"iron_ingot"}},
		{"golden", []string{"gold_ingot"}},
		{"diamond", []string{"diamond"}},
	}
	layouts := []struct {
		tool  string
		cells []wantedCell
	}{
		{"pickaxe", []wantedCell{{0, 0, true}, {0, 1, true}, {0, 2, true}, {1, 1, false}, {2, 1, false}}},
		{"axe", []wantedCell{{0, 0, true}, {0, 1, true}, {1, 0, true}, {1, 1, false}, {2, 1, false}}},
		{"shovel", []wantedCell{{0, 1, true}, {1, 1, false}, {2, 1, false}}},
		{"hoe", []wantedCell{{0, 0, true}, {0, 1, true}, {1, 1, false}, {2, 1, false}}},
		{"sword", []wantedCell{{0, 1, true}, {1, 1, true}, {2, 1, false}}},
	}
	sameNames := func(got, want []string) bool {
		if len(got) != len(want) {
			return false
		}
		counts := make(map[string]int, len(got))
		for _, name := range got {
			counts[name]++
		}
		for _, name := range want {
			counts[name]--
		}
		for _, count := range counts {
			if count != 0 {
				return false
			}
		}
		return true
	}
	for _, material := range materials {
		for _, layout := range layouts {
			name := material.name + "_" + layout.tool
			r, err := recipeFor(name)
			if err != nil {
				t.Fatalf("recipeFor(%s): %v", name, err)
			}
			if len(r.cells) != len(layout.cells) {
				t.Fatalf("recipeFor(%s) has %d cells, want %d", name, len(r.cells), len(layout.cells))
			}
			for i, want := range layout.cells {
				got := r.cells[i]
				if got.row != want.row || got.col != want.col {
					t.Fatalf("recipeFor(%s) cell %d is %d,%d, want %d,%d", name, i, got.row, got.col, want.row, want.col)
				}
				wantNames := []string{"stick"}
				if want.material {
					wantNames = material.names
				}
				if !sameNames(got.need.names, wantNames) {
					t.Fatalf("recipeFor(%s) cell %d accepts %v, want %v", name, i, got.need.names, wantNames)
				}
			}
		}
	}
}

func TestCraftDoesNotChooseTable(t *testing.T) {
	s, cw := placedChan(t)
	s.world.SetState(1, 63, 0, blockByName["crafting_table"])
	items := make([]Item, 46)
	items[9] = Item{ID: itemByName["oak_planks"], Count: 4}
	items[10] = Item{ID: itemByName["stick"], Count: 2}
	check(t, s.handle(setContent(0, items, nil)))
	if err := s.Craft("wooden_pickaxe"); err == nil {
		t.Fatal("Craft chose a crafting table instead of requiring an explicit target")
	}
	if got := drainAll(cw); len(got) != 0 {
		t.Fatalf("Craft sent packets while selecting a table: %v", ids(got))
	}
	if err := s.CraftAt("wooden_pickaxe", [3]int{0, 63, 0}, 1); err == nil {
		t.Fatal("CraftAt accepted a block that is not a crafting table")
	}
}

func TestCooldownTicks(t *testing.T) {
	for _, tc := range []struct {
		name string
		want int
	}{
		{"", 5},
		{"wooden_sword", 13},
		{"diamond_sword", 13},
		{"wooden_pickaxe", 17},
		{"diamond_pickaxe", 17},
		{"wooden_axe", 25},
		{"diamond_axe", 25},
		{"wooden_shovel", 20},
		{"diamond_shovel", 20},
		{"wooden_hoe", 20},
		{"diamond_hoe", 20},
		{"trident", 19},
		{"mace", 20},
	} {
		var held *Item
		if tc.name != "" {
			held = &Item{ID: itemByName[tc.name]}
		}
		if got := cooldownTicks(held); got != tc.want {
			t.Fatalf("cooldown for %q = %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestDigDamageRate(t *testing.T) {
	dirt := blockByName["dirt"]
	stone := blockByName["stone"]
	near := func(got, want float64) bool { return math.Abs(got-want) < 1e-12 }
	if got := digDamage(nil, dirt, true, false); !near(got, 1.0/0.5/30) {
		t.Fatalf("hand on dirt %v, want %v", got, 1.0/0.5/30)
	}
	if got := digDamage(&Item{ID: itemByName["wooden_pickaxe"]}, stone, true, false); !near(got, 2.0/1.5/30) {
		t.Fatalf("pickaxe on stone %v, want %v", got, 2.0/1.5/30)
	}
	if got := digDamage(nil, dirt, false, false); !near(got, 1.0/0.5/30/5) {
		t.Fatalf("hand in air on dirt %v, want %v", got, 1.0/0.5/30/5)
	}
}

var _ = time.Second
