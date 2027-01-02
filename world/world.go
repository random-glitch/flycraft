// Package world holds the blocks the server has sent and describes them to the player's body.
package world

import (
	"sync"

	"github.com/Tnze/go-mc/level"
	"github.com/random-glitch/flycraft/body"
)

type ChangeKind uint8

const (
	ChangeBlock ChangeKind = iota + 1
	ChangeColumn
	ChangeReset
)

type Change struct {
	Kind    ChangeKind
	X, Y, Z int
	State   int
}

type revisionedChange struct {
	revision uint64
	change   Change
}

const changeLogCapacity = 1024

// World is safe for one goroutine writing what the server sends while others read.
type World struct {
	mu          sync.RWMutex
	minY        int
	columns     map[[2]int]*level.Chunk
	revision    uint64
	changes     []revisionedChange
	nextChange  int
	changeCount int
}

// New makes an empty world whose lowest block is at minY.
func New(minY int) *World {
	return &World{minY: minY, columns: make(map[[2]int]*level.Chunk)}
}

func (w *World) Revision() uint64 {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.revision
}

func (w *World) Changes(since uint64, dst []Change) (uint64, []Change, bool) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	current := w.revision
	if since == current {
		return current, dst, true
	}
	if since > current || w.changeCount == 0 {
		return current, dst[:0], false
	}
	oldest := (w.nextChange - w.changeCount + len(w.changes)) % len(w.changes)
	first := w.changes[oldest].revision
	if since < first-1 {
		return current, dst[:0], false
	}
	offset := 0
	if since >= first {
		offset = int(since - first + 1)
	}
	for i := offset; i < w.changeCount; i++ {
		dst = append(dst, w.changes[(oldest+i)%len(w.changes)].change)
	}
	return current, dst, true
}

func (w *World) recordChange(change Change) {
	w.revision++
	if len(w.changes) == 0 {
		w.changes = make([]revisionedChange, changeLogCapacity)
	}
	w.changes[w.nextChange] = revisionedChange{revision: w.revision, change: change}
	w.nextChange = (w.nextChange + 1) % len(w.changes)
	if w.changeCount < len(w.changes) {
		w.changeCount++
	}
}

// SetColumn stores a chunk column. x and z count chunks, not blocks. The World owns c from then on.
func (w *World) SetColumn(x, z int, c *level.Chunk) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.columns == nil {
		w.columns = make(map[[2]int]*level.Chunk)
	}
	w.columns[[2]int{x, z}] = c
	w.recordChange(Change{Kind: ChangeColumn, X: x, Z: z})
}

// DropColumn forgets a column. Dropping one that is not there does nothing.
func (w *World) DropColumn(x, z int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	key := [2]int{x, z}
	if _, ok := w.columns[key]; ok {
		delete(w.columns, key)
		w.recordChange(Change{Kind: ChangeColumn, X: x, Z: z})
	}
}

// Clear forgets every column and sets a new lowest block, for a respawn or a change of dimension.
func (w *World) Clear(minY int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.minY = minY
	w.columns = make(map[[2]int]*level.Chunk)
	w.recordChange(Change{Kind: ChangeReset})
}

// SetState changes one block. It does nothing where no column is loaded or y is outside it.
func (w *World) SetState(x, y, z, state int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	section, index, loaded, inside := w.lookup(x, y, z)
	if !loaded || !inside || section == nil || section.States == nil {
		return
	}
	if int(section.GetBlock(index)) == state {
		return
	}
	section.SetBlock(index, level.BlocksState(state))
	w.recordChange(Change{Kind: ChangeBlock, X: x, Y: y, Z: z, State: state})
}

// State gives the block state number at a block position. ok is false where no column is loaded.
// Above and below a loaded column it is air (0, true).
func (w *World) State(x, y, z int) (state int, ok bool) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	section, index, loaded, inside := w.lookup(x, y, z)
	if !loaded {
		return 0, false
	}
	if !inside || section == nil || section.States == nil {
		return 0, true
	}
	return int(section.GetBlock(index)), true
}

// At implements body.World. Where no column is loaded it is solid, so the player cannot fall out of the known world.
func (w *World) At(x, y, z int) body.Block {
	w.mu.RLock()
	defer w.mu.RUnlock()
	section, index, loaded, inside := w.lookup(x, y, z)
	if !loaded {
		return unloadedBlock
	}
	if !inside || section == nil || section.States == nil {
		return body.Block{}
	}
	return BlockOf(int(section.GetBlock(index)))
}

// lookup returns the section and local index for a block position. The caller
// must hold w.mu for reading or writing. loaded reports a loaded column and
// inside reports whether y is within that column's allocated sections.
func (w *World) lookup(x, y, z int) (section *level.Section, index int, loaded, inside bool) {
	c, loaded := w.columns[[2]int{x >> 4, z >> 4}]
	if !loaded || c == nil {
		return nil, 0, loaded, false
	}
	relativeY := y - w.minY
	if relativeY < 0 {
		return nil, 0, true, false
	}
	sectionIndex := relativeY >> 4
	if sectionIndex >= len(c.Sections) {
		return nil, 0, true, false
	}
	section = &c.Sections[sectionIndex]
	localY := relativeY & 15
	index = localY<<8 | (z&15)<<4 | (x & 15)
	return section, index, true, true
}

// BlockOf gives shape, friction and water for a block state number. Unknown numbers are air.
func BlockOf(state int) body.Block {
	return blockOf(state)
}
