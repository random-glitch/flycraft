package player

import (
	"fmt"
	"strings"
	"time"

	"github.com/Tnze/go-mc/data/packetid"
	pk "github.com/Tnze/go-mc/net/packet"
)

var woodLogs = map[string][]string{
	"oak":      {"oak_log", "stripped_oak_log"},
	"spruce":   {"spruce_log", "stripped_spruce_log"},
	"birch":    {"birch_log", "stripped_birch_log"},
	"jungle":   {"jungle_log", "stripped_jungle_log"},
	"acacia":   {"acacia_log", "stripped_acacia_log"},
	"mangrove": {"mangrove_log", "stripped_mangrove_log"},
	"cherry":   {"cherry_log", "stripped_cherry_log"},
	"bamboo":   {"bamboo_block"},
}

var woodPlanks = map[string]string{
	"oak": "oak_planks", "spruce": "spruce_planks", "birch": "birch_planks",
	"jungle": "jungle_planks", "acacia": "acacia_planks",
	"mangrove": "mangrove_planks", "cherry": "cherry_planks",
	"bamboo": "bamboo_planks",
}

// ingredient is one grid cell's acceptable contents.
type ingredient struct {
	names []string
}

func anyPlanks() ingredient {
	names := make([]string, 0, len(woodPlanks))
	for _, name := range woodPlanks {
		names = append(names, name)
	}
	return ingredient{names: names}
}

func sticksIngredient() ingredient { return ingredient{names: []string{"stick"}} }

func coalIngredient() ingredient { return ingredient{names: []string{"coal", "charcoal"}} }

type recipeCell struct {
	row, col int
	need     ingredient
}

type recipe struct {
	output string
	count  int
	cells  []recipeCell
}

// recipeFor gives the grid layout for making the named item. The layout is
// in 3x3 coordinates; a 2x2 grid uses only the top-left four cells.
func recipeFor(name string) (*recipe, error) {
	if wood, ok := strings.CutSuffix(name, "_planks"); ok {
		logs, ok := woodLogs[wood]
		if !ok {
			return nil, fmt.Errorf("player: no recipe for %s", name)
		}
		return &recipe{output: name, count: 4, cells: []recipeCell{
			{row: 0, col: 0, need: ingredient{names: logs}},
		}}, nil
	}
	if wood, ok := strings.CutSuffix(name, "_slab"); ok {
		planks, ok := woodPlanks[wood]
		if !ok {
			return nil, fmt.Errorf("player: no recipe for %s", name)
		}
		need := ingredient{names: []string{planks}}
		return &recipe{output: name, count: 6, cells: []recipeCell{
			{row: 0, col: 0, need: need},
			{row: 0, col: 1, need: need},
			{row: 0, col: 2, need: need},
		}}, nil
	}
	switch name {
	case "crafting_table":
		return &recipe{output: name, count: 1, cells: []recipeCell{
			{row: 0, col: 0, need: anyPlanks()},
			{row: 0, col: 1, need: anyPlanks()},
			{row: 1, col: 0, need: anyPlanks()},
			{row: 1, col: 1, need: anyPlanks()},
		}}, nil
	case "stick":
		return &recipe{output: name, count: 4, cells: []recipeCell{
			{row: 0, col: 0, need: anyPlanks()},
			{row: 1, col: 0, need: anyPlanks()},
		}}, nil
	case "torch":
		return &recipe{output: name, count: 4, cells: []recipeCell{
			{row: 0, col: 0, need: coalIngredient()},
			{row: 1, col: 0, need: sticksIngredient()},
		}}, nil
	}
	for _, material := range []string{"wooden", "stone", "iron", "golden", "diamond", "netherite"} {
		for _, tool := range []string{"pickaxe", "axe", "shovel", "hoe", "sword"} {
			if name == material+"_"+tool {
				return toolRecipe(name, material, tool)
			}
		}
	}
	return nil, fmt.Errorf("player: no recipe for %s", name)
}

func toolRecipe(name, material, tool string) (*recipe, error) {
	if material == "netherite" {
		return nil, fmt.Errorf("player: %s requires a smithing table upgrade", name)
	}
	var materialIngredient ingredient
	switch material {
	case "wooden":
		materialIngredient = anyPlanks()
	case "stone":
		materialIngredient = ingredient{names: []string{"cobblestone", "cobbled_deepslate", "blackstone"}}
	case "iron":
		materialIngredient = ingredient{names: []string{"iron_ingot"}}
	case "golden":
		materialIngredient = ingredient{names: []string{"gold_ingot"}}
	case "diamond":
		materialIngredient = ingredient{names: []string{"diamond"}}
	default:
		return nil, fmt.Errorf("player: unsupported tool material %s", material)
	}
	cells := []recipeCell{}
	add := func(row, col int, need ingredient) {
		cells = append(cells, recipeCell{row: row, col: col, need: need})
	}
	switch tool {
	case "pickaxe":
		add(0, 0, materialIngredient)
		add(0, 1, materialIngredient)
		add(0, 2, materialIngredient)
		add(1, 1, sticksIngredient())
		add(2, 1, sticksIngredient())
	case "axe":
		add(0, 0, materialIngredient)
		add(0, 1, materialIngredient)
		add(1, 0, materialIngredient)
		add(1, 1, sticksIngredient())
		add(2, 1, sticksIngredient())
	case "shovel":
		add(0, 1, materialIngredient)
		add(1, 1, sticksIngredient())
		add(2, 1, sticksIngredient())
	case "hoe":
		add(0, 0, materialIngredient)
		add(0, 1, materialIngredient)
		add(1, 1, sticksIngredient())
		add(2, 1, sticksIngredient())
	case "sword":
		add(0, 1, materialIngredient)
		add(1, 1, materialIngredient)
		add(2, 1, sticksIngredient())
	default:
		return nil, fmt.Errorf("player: unsupported tool %s", tool)
	}
	return &recipe{output: name, count: 1, cells: cells}, nil
}

func recipeNeedsTable(r *recipe) bool {
	for _, cell := range r.cells {
		if cell.row > 1 || cell.col > 1 {
			return true
		}
	}
	return false
}

// Craft makes the named item in the player's 2x2 grid. Recipes requiring a
// 3x3 grid must be requested with CraftAt and an explicit table target.
func (s *Session) Craft(name string) error {
	r, err := recipeFor(name)
	if err != nil {
		return err
	}
	if recipeNeedsTable(r) {
		return fmt.Errorf("player: %s needs an explicit crafting table; use CraftAt", name)
	}
	return s.craftIn(0, r)
}

func (s *Session) CraftAt(name string, adjacent [3]int, face byte) error {
	if face > 5 {
		return fmt.Errorf("player: face %d is not a block face", face)
	}
	r, err := recipeFor(name)
	if err != nil {
		return err
	}
	s.mu.Lock()
	state, loaded := s.world.State(adjacent[0], adjacent[1], adjacent[2])
	if !loaded {
		s.mu.Unlock()
		return fmt.Errorf("player: column at %v is not loaded", adjacent)
	}
	if blockName(state) != "crafting_table" {
		s.mu.Unlock()
		return fmt.Errorf("player: %v is not a crafting table", adjacent)
	}
	if !s.inReachLocked(adjacent) {
		s.mu.Unlock()
		return fmt.Errorf("player: %v is out of reach", adjacent)
	}
	s.mu.Unlock()
	if err := s.openTable(adjacent, face); err != nil {
		return err
	}
	windowID := s.openWindowID()
	if err := s.craftIn(windowID, r); err != nil {
		s.closeWindow(windowID)
		return err
	}
	s.closeWindow(windowID)
	return nil
}

func (s *Session) openWindowID() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.windowID
}

func (s *Session) openWindowReady() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.windowID != 0 && s.windowReady
}

func (s *Session) openTable(pos [3]int, face byte) error {
	// Aim at the table, then click it. The server opens its window.
	s.mu.Lock()
	s.lookTarget = faceCenter(pos, face)
	s.hasLookTarget = true
	seq := s.nextSeqLocked()
	s.mu.Unlock()

	s.mu.Lock()
	err := s.write(pk.Marshal(packetid.ServerboundUseItemOn, pk.VarInt(0),
		pk.Position{X: pos[0], Y: pos[1], Z: pos[2]},
		pk.VarInt(int32(face)), pk.Float(0.5), pk.Float(0.5), pk.Float(0.5),
		pk.Boolean(false), pk.VarInt(seq)))
	s.mu.Unlock()
	if err != nil {
		return err
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		if s.openWindowReady() {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("player: server did not open a crafting table at %v", pos)
		}
		select {
		case <-s.notify:
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func (s *Session) closeWindow(windowID int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.windowID == windowID {
		s.windowID = 0
		s.windowState = 0
		s.windowReady = false
		s.grid = [9]*Item{}
		s.result = nil
	}
	_ = s.write(pk.Marshal(packetid.ServerboundContainerClose, pk.Byte(windowID)))
}

// craftIn fills the grid of the given window and takes the result.
func (s *Session) craftIn(windowID int, r *recipe) error {
	if err := s.clearGrid(windowID); err != nil {
		return err
	}
	s.mu.Lock()
	s.result = nil
	s.mu.Unlock()
	for _, cell := range r.cells {
		if err := s.fillCell(windowID, cell); err != nil {
			return err
		}
	}
	// Wait for the server to offer the result.
	deadline := time.Now().Add(3 * time.Second)
	for {
		s.mu.Lock()
		got := s.result != nil && s.result.Name() == r.output
		s.mu.Unlock()
		if got {
			break
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("player: server did not offer %s", r.output)
		}
		select {
		case <-s.notify:
		case <-time.After(100 * time.Millisecond):
		}
	}
	// Put any leftover ingredients back first, so the result click starts
	// with an empty cursor.
	if err := s.depositCursor(windowID); err != nil {
		return err
	}
	if err := s.click(windowID, resultWindowSlot(windowID), 0, 0); err != nil {
		return err
	}
	return s.depositCursor(windowID)
}

// clearGrid empties the crafting grid of the given window, putting anything
// in it back into the inventory.
func (s *Session) clearGrid(windowID int) error {
	gridSize := 4
	if windowID != 0 {
		gridSize = 9
	}
	for index := 0; index < gridSize; index++ {
		s.mu.Lock()
		occupied := s.grid[index] != nil
		s.mu.Unlock()
		if !occupied {
			continue
		}
		if err := s.click(windowID, gridWindowSlot(windowID, index), 0, 0); err != nil {
			return err
		}
		if err := s.depositCursor(windowID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Session) fillCell(windowID int, cell recipeCell) error {
	// Reuse what is already on the cursor when it fits the cell.
	s.mu.Lock()
	if !s.cursorMatchesLocked(cell.need) {
		s.mu.Unlock()
		// Find an ingredient in the inventory and pick it up.
		s.mu.Lock()
		slot := -1
		for _, name := range cell.need.names {
			if found, _ := s.findItemLocked(name); found >= 0 {
				slot = found
				break
			}
		}
		s.mu.Unlock()
		if slot < 0 {
			return fmt.Errorf("player: crafting needs %v, none in the inventory", cell.need.names)
		}
		if err := s.click(windowID, inventoryWindowSlot(windowID, slot), 0, 0); err != nil {
			return err
		}
	} else {
		s.mu.Unlock()
	}
	index := cell.row*3 + cell.col
	if windowID == 0 {
		index = cell.row*2 + cell.col
	}
	return s.placeOne(windowID, gridWindowSlot(windowID, index))
}

// cursorMatchesLocked reports whether the cursor holds an item the cell
// accepts.
func (s *Session) cursorMatchesLocked(need ingredient) bool {
	if s.cursor == nil {
		return false
	}
	for _, name := range need.names {
		if s.cursor.Name() == name {
			return true
		}
	}
	return false
}

// depositCursor puts whatever is on the cursor into the first empty
// inventory slot, main first, then hotbar.
func (s *Session) depositCursor(windowID int) error {
	s.mu.Lock()
	carrying := s.cursor != nil
	s.mu.Unlock()
	if !carrying {
		return nil
	}
	for slot := 9; slot <= localMainMax; slot++ {
		s.mu.Lock()
		empty := s.inventory[slot] == nil
		s.mu.Unlock()
		if empty {
			return s.click(windowID, inventoryWindowSlot(windowID, slot), 0, 0)
		}
	}
	for slot := 0; slot <= localHotbarMax; slot++ {
		s.mu.Lock()
		empty := s.inventory[slot] == nil
		s.mu.Unlock()
		if empty {
			return s.click(windowID, inventoryWindowSlot(windowID, slot), 0, 0)
		}
	}
	return fmt.Errorf("player: no empty inventory slot for the crafted item")
}

// faceCenter is the point to look at for a face of a block.
func faceCenter(pos [3]int, face byte) [3]float64 {
	switch face {
	case 0:
		return [3]float64{float64(pos[0]) + 0.5, float64(pos[1]), float64(pos[2]) + 0.5}
	case 1:
		return [3]float64{float64(pos[0]) + 0.5, float64(pos[1]) + 1, float64(pos[2]) + 0.5}
	case 2:
		return [3]float64{float64(pos[0]) + 0.5, float64(pos[1]) + 0.5, float64(pos[2])}
	case 3:
		return [3]float64{float64(pos[0]) + 0.5, float64(pos[1]) + 0.5, float64(pos[2]) + 1}
	case 4:
		return [3]float64{float64(pos[0]), float64(pos[1]) + 0.5, float64(pos[2]) + 0.5}
	default:
		return [3]float64{float64(pos[0]) + 1, float64(pos[1]) + 0.5, float64(pos[2]) + 0.5}
	}
}

const eyeHeight = 1.62
