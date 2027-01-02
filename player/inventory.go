package player

import (
	"fmt"
	"time"

	"github.com/Tnze/go-mc/data/packetid"
	pk "github.com/Tnze/go-mc/net/packet"
)

const (
	// Local slot numbers for the player's own inventory, as they appear in
	// window 0. Hotbar 0-8, main 9-35, armor 36-39, offhand 40.
	localHotbarMax = 8
	localMainMax   = 35
	localArmorMax  = 39
	localOffhand   = 40
	localSlotCount = 41
)

// Inventory returns a copy of the player's own inventory, 41 slots: hotbar
// 0-8, main 9-35, armor 36-39, offhand 40. Empty slots are nil.
func (s *Session) Inventory() []*Item {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]*Item, localSlotCount)
	for i, it := range s.inventory {
		if it != nil {
			c := *it
			out[i] = &c
		}
	}
	return out
}

// HeldItem returns the item in the selected hotbar slot, or nil.
func (s *Session) HeldItem() *Item {
	s.mu.Lock()
	defer s.mu.Unlock()
	it := s.inventory[s.hotbar]
	if it == nil {
		return nil
	}
	c := *it
	return &c
}

// Hotbar returns the selected hotbar slot, 0-8.
func (s *Session) Hotbar() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hotbar
}

func (s *Session) heldItemLocked() *Item {
	return s.inventory[s.hotbar]
}

func (s *Session) selectSlotLocked(slot int) error {
	if slot < 0 || slot > localHotbarMax {
		return fmt.Errorf("player: hotbar slot %d is out of range", slot)
	}
	if s.hotbar == slot {
		return nil
	}
	if err := s.write(pk.Marshal(packetid.ServerboundSetCarriedItem, pk.Short(slot))); err != nil {
		return err
	}
	s.hotbar = slot
	return nil
}

// SelectSlot selects a hotbar slot, 0-8.
func (s *Session) SelectSlot(slot int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.selectSlotLocked(slot)
}

// findItemLocked returns the first local slot holding an item with the given
// name. The server gives and drops items into every slot, armor and offhand
// included, so all 41 are searched.
func (s *Session) findItemLocked(name string) (int, *Item) {
	for slot := 0; slot < localSlotCount; slot++ {
		if it := s.inventory[slot]; it != nil && it.Name() == name {
			return slot, it
		}
	}
	return -1, nil
}

// Hold puts the named item in hand: it selects the hotbar slot holding it,
// moving it into an empty hotbar slot first if it is elsewhere. The item
// must be in the inventory.
func (s *Session) Hold(name string) error {
	s.mu.Lock()
	slot, _ := s.findItemLocked(name)
	if slot < 0 {
		s.mu.Unlock()
		return fmt.Errorf("player: no %s in the inventory", name)
	}
	if slot <= localHotbarMax {
		s.mu.Unlock()
		return s.SelectSlot(slot)
	}
	s.mu.Unlock()

	// Move it into the hotbar: first empty slot, else swap with slot 0.
	s.mu.Lock()
	dest := 0
	for i := 0; i <= localHotbarMax; i++ {
		if s.inventory[i] == nil {
			dest = i
			break
		}
	}
	s.mu.Unlock()

	if err := s.click(0, inventoryWindowSlot(0, slot), 0, 0); err != nil {
		return err
	}
	if err := s.click(0, inventoryWindowSlot(0, dest), 0, 0); err != nil {
		return err
	}
	s.mu.Lock()
	stillCarrying := s.cursor != nil
	s.mu.Unlock()
	if stillCarrying {
		// The swap put the old hotbar item on the cursor; put it back.
		if err := s.click(0, inventoryWindowSlot(0, slot), 0, 0); err != nil {
			return err
		}
	}
	return s.SelectSlot(dest)
}

// click sends one container click and waits for the server to answer with
// the new contents of that slot. The click carries whatever is on the
// cursor, and the cursor is updated to what the click leaves on it.
func (s *Session) click(windowID int, slot int16, button byte, mode int32) error {
	return s.clickWith(windowID, slot, button, mode, nil, false)
}

// placeOne puts one item from the cursor into the given window slot, and
// waits for the server's answer. The rest of the stack stays on the cursor.
func (s *Session) placeOne(windowID int, slot int16) error {
	s.mu.Lock()
	empty := s.cursor == nil
	s.mu.Unlock()
	if empty {
		return fmt.Errorf("player: nothing on the cursor")
	}
	return s.clickWith(windowID, slot, 1, 0, nil, true)
}

// clickWith sends one changed container click and waits until the server has
// advanced the active window and confirmed the predicted cursor and slot.
func (s *Session) clickWith(windowID int, slot int16, button byte, mode int32, carried *Item, partial bool) error {
	s.clickMu.Lock()
	defer s.clickMu.Unlock()

	s.mu.Lock()
	beforeState := s.windowState
	beforeContent := s.contentVersion
	resultKey := [2]int{windowID, 0}
	resultVersion := s.slotVersion[resultKey]
	beforeCursor := itemOrNil(s.cursor)
	beforeSlot := itemOrNil(s.windowSlotItemLocked(windowID, slot))
	if carried == nil {
		carried = itemOrNil(s.cursor)
	}
	expectedCursor, expectedSlot, err := s.clickLocked(windowID, slot, button, mode, carried, partial)
	changed := !sameStack(beforeCursor, expectedCursor) || !sameStack(beforeSlot, expectedSlot)
	crafting := slot == 0 || (windowID == 0 && slot >= 1 && slot <= 4) || (windowID != 0 && slot >= 1 && slot <= 9)
	if err == nil && changed {
		err = s.syncWindowLocked(windowID, expectedCursor)
	}
	s.mu.Unlock()
	if err != nil {
		return err
	}
	if !changed {
		return nil
	}

	deadline := time.Now().Add(5 * time.Second)
	for {
		s.mu.Lock()
		stateAdvanced := s.windowState > beforeState
		contentAdvanced := s.contentVersion > beforeContent
		resultAdvanced := !crafting || s.slotVersion[resultKey] > resultVersion
		cursorOK := sameStack(s.cursor, expectedCursor)
		targetOK := slot == 0 || sameStack(s.windowSlotItemLocked(windowID, slot), expectedSlot)
		done := stateAdvanced && contentAdvanced && resultAdvanced && cursorOK && targetOK
		s.mu.Unlock()
		if done {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("player: server did not answer click on window %d slot %d", windowID, slot)
		}
		select {
		case <-s.notify:
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func (s *Session) syncWindowLocked(windowID int, cursor *Item) error {
	changes := []pk.Tuple{}
	var carriedItem Item
	if cursor != nil {
		carriedItem = *cursor
	}
	return s.write(pk.Marshal(packetid.ServerboundContainerClick,
		pk.Byte(windowID), pk.VarInt(-1), pk.Short(-999), pk.Byte(2),
		pk.VarInt(5), pk.Array(&changes), &carriedItem))
}

// clickLocked sends a container click. Caller holds mu.
func (s *Session) clickLocked(windowID int, slot int16, button byte, mode int32, carried *Item, partial bool) (*Item, *Item, error) {
	if mode != 0 {
		return nil, nil, fmt.Errorf("player: unsupported container click mode %d", mode)
	}
	prev := itemOrNil(s.windowSlotItemLocked(windowID, slot))
	carried = itemOrNil(carried)
	var nextCursor, nextSlot *Item
	if button == 1 || partial {
		switch {
		case prev == nil && carried == nil:
		case prev == nil:
			nextSlot = stackWithCount(carried, 1)
			nextCursor = stackWithCount(carried, carried.Count-1)
		case carried == nil:
			nextCursor = stackWithCount(prev, (prev.Count+1)/2)
			nextSlot = stackWithCount(prev, prev.Count/2)
		case prev.ID == carried.ID && prev.Count < prev.StackSize():
			nextSlot = stackWithCount(prev, prev.Count+1)
			nextCursor = stackWithCount(carried, carried.Count-1)
		case prev.ID == carried.ID:
			nextCursor = stackWithCount(prev, (prev.Count+1)/2)
			nextSlot = stackWithCount(prev, prev.Count/2)
		default:
			nextSlot = carried
			nextCursor = prev
		}
	} else {
		switch {
		case prev == nil && carried == nil:
		case prev == nil:
			nextSlot = carried
		case carried == nil:
			nextCursor = prev
		case prev.ID == carried.ID:
			total := prev.Count + carried.Count
			max := prev.StackSize()
			if max <= 0 {
				max = 64
			}
			nextSlot = stackWithCount(prev, total)
			if total > max {
				nextSlot = stackWithCount(prev, max)
				nextCursor = stackWithCount(carried, total-max)
			}
		default:
			nextSlot = carried
			nextCursor = prev
		}
	}
	s.cursor = itemOrNil(nextCursor)
	s.setWindowSlotValueLocked(windowID, slot, itemOrNil(nextSlot))
	var changedItem Item
	if nextSlot != nil {
		changedItem = *nextSlot
	}
	changes := []pk.Tuple{{pk.Short(slot), changedItem}}
	var carriedItem Item
	if nextCursor != nil {
		carriedItem = *nextCursor
	}
	err := s.write(pk.Marshal(packetid.ServerboundContainerClick,
		pk.Byte(windowID), pk.VarInt(s.windowState), pk.Short(slot), pk.Byte(button),
		pk.VarInt(mode), pk.Array(&changes), &carriedItem))
	return itemOrNil(nextCursor), itemOrNil(nextSlot), err
}

func stackWithCount(it *Item, count int) *Item {
	if it == nil || count <= 0 {
		return nil
	}
	c := *it
	c.Count = count
	return &c
}

// signal wakes anything waiting on a container answer.
func (s *Session) signalLocked() {
	select {
	case s.notify <- struct{}{}:
	default:
	}
}

// containerSetContentLocked runs under handle's lock.
func (s *Session) containerSetContentLocked(p pk.Packet) error {
	var windowID pk.Byte
	var stateID pk.VarInt
	var items []Item
	var carried Item
	if err := p.Scan(&windowID, &stateID, pk.Array(&items), &carried); err != nil {
		return err
	}
	if int(windowID) != s.windowID || int32(stateID) < s.windowState {
		return nil
	}
	s.windowState = int32(stateID)
	s.windowReady = true
	s.contentVersion++
	s.cursor = itemOrNil(&carried)
	for slot, it := range items {
		s.setWindowSlotLocked(int(windowID), int16(slot), itemOrNil(&it))
		s.opInventoryLocked(int(windowID), int16(slot), itemOrNil(&it))
	}
	s.signalLocked()
	return nil
}

// containerSetSlotLocked runs under handle's lock.
func (s *Session) containerSetSlotLocked(p pk.Packet) error {
	var windowID pk.Byte
	var stateID pk.VarInt
	var slot pk.Short
	var item Item
	if err := p.Scan(&windowID, &stateID, &slot, &item); err != nil {
		return err
	}
	// Window -1, slot -1 is the cursor. It is not a window-state update.
	if windowID == -1 && slot == -1 {
		if s.windowReady && int32(stateID) >= s.windowState {
			s.windowState = int32(stateID)
			s.cursor = itemOrNil(&item)
			s.signalLocked()
		}
		return nil
	}
	window := int(windowID)
	if window < 0 || (window != 0 && window != s.windowID) {
		return nil
	}
	if window == 0 && s.windowID != 0 {
		// The player-inventory region can still change while a table is open.
		// Apply those slots, but do not let their state ID replace the table's.
		s.setWindowSlotLocked(0, int16(slot), itemOrNil(&item))
		s.opInventoryLocked(0, int16(slot), itemOrNil(&item))
		s.signalLocked()
		return nil
	}
	if int32(stateID) < s.windowState {
		return nil
	}
	s.windowState = int32(stateID)
	s.setWindowSlotLocked(window, int16(slot), itemOrNil(&item))
	s.signalLocked()
	s.opInventoryLocked(window, int16(slot), itemOrNil(&item))
	return nil
}

// localSlotForWindow maps a window slot to the local inventory index it
// backs, or -1 for the result and crafting grid slots, which live outside
// the inventory.
func localSlotForWindow(windowID int, slot int16) int {
	if windowID == 0 {
		switch {
		case slot >= 5 && slot <= 8:
			return 36 + int(slot) - 5
		case slot >= 9 && slot <= 35:
			return int(slot)
		case slot >= 36 && slot <= 44:
			return int(slot) - 36
		case slot == 45:
			return localOffhand
		}
		return -1
	}
	switch {
	case slot >= 10 && slot <= 36:
		return int(slot) - 1
	case slot >= 37 && slot <= 45:
		return int(slot) - 37
	}
	return -1
}

// setWindowSlotLocked applies one window slot from the server. Window 0 is
// the player's own inventory: 0 result, 1-4 grid, 5-8 armour, 9-35 main,
// 36-44 hotbar, 45 offhand. Any other window is a crafting table: 0 result,
// 1-9 grid, 10-36 main, 37-45 hotbar.
func (s *Session) setWindowSlotLocked(windowID int, slot int16, it *Item) {
	s.slotVersion[[2]int{windowID, int(slot)}]++
	s.setWindowSlotValueLocked(windowID, slot, it)
}

func (s *Session) setWindowSlotValueLocked(windowID int, slot int16, it *Item) {
	if windowID == 0 {
		switch {
		case slot == 0:
			if s.windowID == 0 {
				s.result = it
			}
		case slot >= 1 && slot <= 4:
			if s.windowID == 0 {
				s.grid[slot-1] = it
			}
		case slot >= 5 && slot <= 8:
			s.inventory[36+int(slot)-5] = it
		case slot >= 9 && slot <= 35:
			s.inventory[slot] = it
		case slot >= 36 && slot <= 44:
			s.inventory[slot-36] = it
		case slot == 45:
			s.inventory[localOffhand] = it
		}
		return
	}
	if windowID != s.windowID {
		return
	}
	switch {
	case slot == 0:
		s.result = it
	case slot >= 1 && slot <= 9:
		s.grid[slot-1] = it
	case slot >= 10 && slot <= 36:
		s.inventory[slot-1] = it
	case slot >= 37 && slot <= 45:
		s.inventory[slot-37] = it
	}
}

// windowSlotItemLocked reads one window slot, in window coordinates.
func (s *Session) windowSlotItemLocked(windowID int, slot int16) *Item {
	if windowID == 0 {
		switch {
		case slot == 0:
			if s.windowID == 0 {
				return s.result
			}
		case slot >= 1 && slot <= 4:
			if s.windowID == 0 {
				return s.grid[slot-1]
			}
		case slot >= 5 && slot <= 8:
			return s.inventory[36+int(slot)-5]
		case slot >= 9 && slot <= 35:
			return s.inventory[slot]
		case slot >= 36 && slot <= 44:
			return s.inventory[slot-36]
		case slot == 45:
			return s.inventory[localOffhand]
		}
		return nil
	}
	if windowID != s.windowID {
		return nil
	}
	switch {
	case slot == 0:
		return s.result
	case slot >= 1 && slot <= 9:
		return s.grid[slot-1]
	case slot >= 10 && slot <= 36:
		return s.inventory[slot-1]
	case slot >= 37 && slot <= 45:
		return s.inventory[slot-37]
	}
	return nil
}

// inventoryWindowSlot converts a local inventory slot to the window slot ID
// used when the given window is open.
func inventoryWindowSlot(windowID, local int) int16 {
	if windowID == 0 {
		switch {
		case local <= localHotbarMax:
			return int16(36 + local)
		case local <= localMainMax:
			return int16(local)
		case local <= localArmorMax:
			return int16(5 + local - 36)
		default:
			return 45
		}
	}
	switch {
	case local <= localHotbarMax:
		return int16(37 + local)
	default:
		return int16(local + 1)
	}
}

// gridWindowSlot converts a crafting grid index to the window slot ID used
// when the given window is open.
func gridWindowSlot(windowID, index int) int16 {
	return int16(index + 1)
}

// resultWindowSlot is the result slot ID for the given window.
func resultWindowSlot(windowID int) int16 {
	return 0
}

func itemOrNil(it *Item) *Item {
	if it == nil || !it.Present() {
		return nil
	}
	c := *it
	return &c
}
