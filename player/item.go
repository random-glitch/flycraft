package player

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"

	pk "github.com/Tnze/go-mc/net/packet"
)

//go:embed blockdata.json.gz
var blockdataGz []byte

type blockStateProperty struct {
	Name      string   `json:"name"`
	Type      string   `json:"type"`
	NumValues int      `json:"num_values"`
	Values    []string `json:"values,omitempty"`
}

type blockEntry struct {
	Name     string               `json:"name"`
	Min      int                  `json:"min"`
	Max      int                  `json:"max"`
	Hardness float32              `json:"hardness"`
	Category string               `json:"category"`
	Harvest  []int32              `json:"harvest"`
	States   []blockStateProperty `json:"states,omitempty"`
}

type itemEntry struct {
	ID        int32   `json:"id"`
	Name      string  `json:"name"`
	Category  string  `json:"category"`
	Speed     float32 `json:"speed"`
	StackSize int     `json:"stackSize"`
}

type blockdata struct {
	Blocks []blockEntry `json:"blocks"`
	Items  []itemEntry  `json:"items"`
}

// digInfo is the digging facts for one block state.
type digInfo struct {
	hardness float32
	category string
	harvest  []int32 // item IDs that harvest it; empty means any tool does
}

type itemInfo struct {
	name      string
	category  string
	speed     float32
	stackSize int
}

var (
	stateDigInfo      []digInfo
	stateBlockName    []string
	stateBlockCommand []string
	itemByID          map[int32]itemInfo
	itemByName        map[string]int32 // item name -> registry ID
	blockByName       map[string]int   // block name -> first state ID
)

func init() {
	if err := loadBlockdata(); err != nil {
		panic("player: load blockdata: " + err.Error())
	}
}

func loadBlockdata() error {
	r, err := gzip.NewReader(bytes.NewReader(blockdataGz))
	if err != nil {
		return err
	}
	defer r.Close()
	var data blockdata
	if err := json.NewDecoder(r).Decode(&data); err != nil {
		return err
	}
	maxState := 0
	for _, b := range data.Blocks {
		if b.Max > maxState {
			maxState = b.Max
		}
	}
	stateDigInfo = make([]digInfo, maxState+1)
	stateBlockName = make([]string, maxState+1)
	stateBlockCommand = make([]string, maxState+1)
	for _, b := range data.Blocks {
		harvest := b.Harvest
		if harvest == nil {
			harvest = []int32{}
		}
		info := digInfo{hardness: b.Hardness, category: b.Category, harvest: harvest}
		commands, err := blockCommands(b.Name, b.Min, b.Max, b.States)
		if err != nil {
			return fmt.Errorf("block %s: %w", b.Name, err)
		}
		for i, state := 0, b.Min; state <= b.Max; state, i = state+1, i+1 {
			stateDigInfo[state] = info
			stateBlockName[state] = b.Name
			stateBlockCommand[state] = commands[i]
		}
	}
	itemByID = make(map[int32]itemInfo, len(data.Items))
	itemByName = make(map[string]int32, len(data.Items))
	for _, it := range data.Items {
		itemByID[it.ID] = itemInfo{name: it.Name, category: it.Category, speed: it.Speed, stackSize: it.StackSize}
		itemByName[it.Name] = it.ID
	}
	blockByName = make(map[string]int, len(data.Blocks))
	for _, b := range data.Blocks {
		blockByName[b.Name] = b.Min
	}
	return nil
}

func blockCommands(name string, min, max int, properties []blockStateProperty) ([]string, error) {
	count := max - min + 1
	if count <= 0 {
		return nil, fmt.Errorf("invalid state range %d..%d", min, max)
	}
	if len(properties) == 0 {
		if count != 1 {
			return nil, fmt.Errorf("state range %d..%d has no properties", min, max)
		}
		return []string{"minecraft:" + name}, nil
	}
	commands := make([]string, count)
	for i := range commands {
		command, err := blockCommand(name, properties, i)
		if err != nil {
			return nil, err
		}
		commands[i] = command
	}
	return commands, nil
}

func blockCommand(name string, properties []blockStateProperty, index int) (string, error) {
	if index < 0 {
		return "", fmt.Errorf("negative state index %d", index)
	}
	values := make([]string, len(properties))
	remaining := index
	for i := len(properties) - 1; i >= 0; i-- {
		options, err := blockPropertyValues(properties[i])
		if err != nil {
			return "", err
		}
		if len(options) == 0 {
			return "", fmt.Errorf("property %s has no values", properties[i].Name)
		}
		values[i] = options[remaining%len(options)]
		remaining /= len(options)
	}
	if remaining != 0 {
		return "", fmt.Errorf("state index %d exceeds properties for %s", index, name)
	}
	command := "minecraft:" + name + "["
	for i, property := range properties {
		if i > 0 {
			command += ","
		}
		command += property.Name + "=" + values[i]
	}
	return command + "]", nil
}

func blockPropertyValues(property blockStateProperty) ([]string, error) {
	if property.Type == "bool" {
		if property.NumValues != 2 {
			return nil, fmt.Errorf("property %s has %d boolean values", property.Name, property.NumValues)
		}
		return []string{"true", "false"}, nil
	}
	if len(property.Values) > 0 {
		if property.NumValues != len(property.Values) {
			return nil, fmt.Errorf("property %s has %d values, want %d", property.Name, len(property.Values), property.NumValues)
		}
		return property.Values, nil
	}
	if property.Type == "int" && property.NumValues > 0 {
		values := make([]string, property.NumValues)
		for i := range values {
			values[i] = strconv.Itoa(i)
		}
		return values, nil
	}
	return nil, fmt.Errorf("property %s has no values", property.Name)
}

func BlockStateCommand(state int) (string, bool) {
	if state < 0 || state >= len(stateBlockCommand) {
		return "", false
	}
	command := stateBlockCommand[state]
	return command, command != ""
}

// isBlockItem reports whether the item is a block that can be placed.
func isBlockItem(it *Item) bool {
	_, ok := blockByName[it.Name()]
	return ok
}

func BlockState(name string) (int, bool) {
	state, ok := blockByName[name]
	return state, ok
}

// blockName gives the block's name for a state number.
func blockName(state int) string {
	if state < 0 || state >= len(stateBlockName) {
		return ""
	}
	return stateBlockName[state]
}

// digInfoFor gives the digging facts for a block state, or false for an
// unknown state number.
func digInfoFor(state int) (digInfo, bool) {
	if state < 0 || state >= len(stateDigInfo) {
		return digInfo{}, false
	}
	return stateDigInfo[state], true
}

// itemName gives the item's name for its registry ID.
func itemName(id int32) string {
	if info, ok := itemByID[id]; ok {
		return info.name
	}
	return fmt.Sprintf("item_%d", id)
}

// digSpeed is how fast the held item breaks a block of the given state,
// and whether it harvests it. With no item in hand the speed is 1 and the
// block is harvested only when any tool harvests it.
func digSpeed(held *Item, state int) (speed float64, harvestable bool) {
	info, ok := digInfoFor(state)
	if !ok {
		return 1.0, false
	}
	harvestable = len(info.harvest) == 0
	if held != nil {
		if _, ok := itemByID[held.ID]; ok {
			harvestable = len(info.harvest) == 0 || hasItem(info.harvest, held.ID)
		}
	}
	if held == nil {
		return 1.0, harvestable
	}
	tool, ok := itemByID[held.ID]
	if !ok || tool.speed == 0 {
		return 1.0, harvestable
	}
	if info.category == tool.category || hasItem(info.harvest, held.ID) {
		return float64(tool.speed), harvestable
	}
	return 1.0, harvestable
}

func hasItem(ids []int32, id int32) bool {
	i := sort.Search(len(ids), func(i int) bool { return ids[i] >= id })
	return i < len(ids) && ids[i] == id
}

// digDamage is how much of a block one tick of digging breaks, using the
// vanilla rule: tool speed over hardness over 30, or over 100 when the
// tool cannot harvest it, and five times slower in the air or with the
// head under water. A hardness of 0 breaks at once; below 0 never breaks.
func digDamage(held *Item, state int, onGround, headInWater bool) float64 {
	info, ok := digInfoFor(state)
	if !ok || info.hardness < 0 {
		return 0
	}
	if info.hardness == 0 {
		return math.Inf(1)
	}
	speed, harvestable := digSpeed(held, state)
	damage := speed / float64(info.hardness) / 30
	if !harvestable {
		damage = speed / float64(info.hardness) / 100
	}
	if !onGround || headInWater {
		damage /= 5
	}
	return damage
}

// Item is one item stack, as the server sends it in inventory packets. The
// components are decoded so the two the player cares about, damage and
// food, can be read; everything is kept so the stack re-encodes exactly.
type Item struct {
	ID         int32
	Count      int
	components []componentData // added components, with values
	removed    []int32         // removed component ids
}

type componentData struct {
	id  int32
	v   any
	raw []byte
}

// ReadFrom decodes one Slot: count (VarInt, 0 means empty and nothing
// follows), id (VarInt), the number of added components, the number of
// removed components, the added ones (id and value), then the removed ones
// (id only).
func (it *Item) ReadFrom(r io.Reader) (int64, error) {
	var count pk.VarInt
	n, err := count.ReadFrom(r)
	if err != nil {
		return n, err
	}
	if count == 0 {
		it.ID, it.Count, it.components, it.removed = 0, 0, nil, nil
		return n, nil
	}
	var id pk.VarInt
	n1, err := id.ReadFrom(r)
	if err != nil {
		return n + n1, err
	}
	var added pk.VarInt
	n2, err := added.ReadFrom(r)
	if err != nil {
		return n + n1 + n2, err
	}
	var removed pk.VarInt
	n3, err := removed.ReadFrom(r)
	if err != nil {
		return n + n1 + n2 + n3, err
	}
	it.ID, it.Count = int32(id), int(count)
	total := n + n1 + n2 + n3
	it.components = make([]componentData, 0, added)
	for i := int32(0); i < int32(added); i++ {
		var cid pk.VarInt
		n4, err := cid.ReadFrom(r)
		if err != nil {
			return total + n4, err
		}
		var value bytes.Buffer
		v, n5, err := readComponent(io.TeeReader(r, &value), int32(cid))
		if err != nil {
			return total + n4 + n5, fmt.Errorf("component %d: %w", cid, err)
		}
		raw := value.Bytes()
		if raw == nil {
			raw = []byte{}
		}
		it.components = append(it.components, componentData{id: int32(cid), v: v, raw: raw})
		total += n4 + n5
	}
	it.removed = make([]int32, 0, removed)
	for i := int32(0); i < int32(removed); i++ {
		var cid pk.VarInt
		n4, err := cid.ReadFrom(r)
		if err != nil {
			return total + n4, err
		}
		it.removed = append(it.removed, int32(cid))
		total += n4
	}
	return total, nil
}

func (it Item) WriteTo(w io.Writer) (int64, error) {
	if it.Count == 0 || it.ID == 0 {
		return pk.VarInt(0).WriteTo(w)
	}
	n, err := pk.VarInt(int32(it.Count)).WriteTo(w)
	if err != nil {
		return n, err
	}
	n1, err := pk.VarInt(it.ID).WriteTo(w)
	n += n1
	if err != nil {
		return n, err
	}
	n1, err = pk.VarInt(int32(len(it.components))).WriteTo(w)
	n += n1
	if err != nil {
		return n, err
	}
	n1, err = pk.VarInt(int32(len(it.removed))).WriteTo(w)
	n += n1
	if err != nil {
		return n, err
	}
	for _, c := range it.components {
		n1, err = pk.VarInt(c.id).WriteTo(w)
		n += n1
		if err != nil {
			return n, err
		}
		if c.raw != nil {
			var written int
			written, err = w.Write(c.raw)
			n1 = int64(written)
		} else {
			n1, err = writeComponent(w, c.id, c.v)
		}
		n += n1
		if err != nil {
			return n, err
		}
	}
	for _, id := range it.removed {
		n1, err = pk.VarInt(id).WriteTo(w)
		n += n1
		if err != nil {
			return n, err
		}
	}
	return n, nil
}

// Present reports whether this is a real stack rather than an empty slot.
func (it *Item) Present() bool {
	return it.Count != 0
}

// StackSize is how many of this item a slot holds, 64 when unknown.
func (it *Item) StackSize() int {
	if info, ok := itemByID[it.ID]; ok && info.stackSize > 0 {
		return info.stackSize
	}
	return 64
}

// Name gives the item's name, like "wooden_pickaxe".
func (it *Item) Name() string { return itemName(it.ID) }

// Damage gives the damage component, 0 when the item is undamaged.
func (it *Item) Damage() int32 {
	for _, c := range it.components {
		if c.id == 3 {
			if v, ok := c.v.(pk.VarInt); ok {
				return int32(v)
			}
		}
	}
	return 0
}

// Food gives the food component, or nil when the item is not food.
func (it *Item) Food() *foodComponent {
	for _, c := range it.components {
		if c.id == 20 {
			if v, ok := c.v.(foodComponent); ok {
				return &v
			}
		}
	}
	if it.Name() == "bread" {
		return &foodComponent{Nutrition: 5, Saturation: 6, EatSeconds: 1.6}
	}
	return nil
}

// sameStack reports whether two stacks hold the same item in the same
// state, for telling that the server has changed a slot.
func sameStack(a, b *Item) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.ID != b.ID || a.Count != b.Count {
		return false
	}
	ab, _ := encodeItem(a)
	bb, _ := encodeItem(b)
	return bytes.Equal(ab, bb)
}

func encodeItem(it *Item) ([]byte, error) {
	var buf bytes.Buffer
	if _, err := it.WriteTo(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// nbtValue is one NBT tag in network format, held as a generic value so it
// can be written back out.
type nbtValue struct{ v any }

func (n *nbtValue) ReadFrom(r io.Reader) (int64, error) {
	return pk.NBTField{V: &n.v}.ReadFrom(r)
}

func (n nbtValue) WriteTo(w io.Writer) (int64, error) {
	return pk.NBTField{V: n.v}.WriteTo(w)
}

type optNBT struct {
	Has pk.Boolean
	Val nbtValue
}

type optUUID struct {
	Has pk.Boolean
	Val pk.UUID
}

type optString struct {
	Has pk.Boolean
	Val pk.String
}

type optBool struct {
	Has pk.Boolean
	Val pk.Boolean
}

type optVarInt struct {
	Has pk.Boolean
	Val pk.VarInt
}

type optInt struct {
	Has pk.Boolean
	Val pk.Int
}

func (o *optNBT) ReadFrom(r io.Reader) (int64, error)    { return optRead(r, &o.Has, &o.Val) }
func (o optNBT) WriteTo(w io.Writer) (int64, error)      { return optWrite(w, o.Has, o.Val) }
func (o *optUUID) ReadFrom(r io.Reader) (int64, error)   { return optRead(r, &o.Has, &o.Val) }
func (o optUUID) WriteTo(w io.Writer) (int64, error)     { return optWrite(w, o.Has, o.Val) }
func (o *optString) ReadFrom(r io.Reader) (int64, error) { return optRead(r, &o.Has, &o.Val) }
func (o optString) WriteTo(w io.Writer) (int64, error)   { return optWrite(w, o.Has, o.Val) }
func (o *optBool) ReadFrom(r io.Reader) (int64, error)   { return optRead(r, &o.Has, &o.Val) }
func (o optBool) WriteTo(w io.Writer) (int64, error)     { return optWrite(w, o.Has, o.Val) }
func (o *optVarInt) ReadFrom(r io.Reader) (int64, error) { return optRead(r, &o.Has, &o.Val) }
func (o optVarInt) WriteTo(w io.Writer) (int64, error)   { return optWrite(w, o.Has, o.Val) }
func (o *optInt) ReadFrom(r io.Reader) (int64, error)    { return optRead(r, &o.Has, &o.Val) }
func (o optInt) WriteTo(w io.Writer) (int64, error)      { return optWrite(w, o.Has, o.Val) }

func optRead[T any](r io.Reader, has *pk.Boolean, val *T) (int64, error) {
	n, err := has.ReadFrom(r)
	if err != nil || !bool(*has) {
		return n, err
	}
	n1, err := any(val).(pk.FieldDecoder).ReadFrom(r)
	return n + n1, err
}

func optWrite[T any](w io.Writer, has pk.Boolean, val T) (int64, error) {
	n, err := has.WriteTo(w)
	if err != nil || !bool(has) {
		return n, err
	}
	n1, err := any(&val).(pk.FieldEncoder).WriteTo(w)
	return n + n1, err
}

type enchantment struct {
	ID    pk.VarInt
	Level pk.VarInt
}

func (e *enchantment) ReadFrom(r io.Reader) (int64, error) {
	return pk.Tuple{&e.ID, &e.Level}.ReadFrom(r)
}

func (e enchantment) WriteTo(w io.Writer) (int64, error) {
	return pk.Tuple{&e.ID, &e.Level}.WriteTo(w)
}

type canBreakEntry struct {
	Block     pk.String
	Predicate optNBT
}

func (c *canBreakEntry) ReadFrom(r io.Reader) (int64, error) {
	return pk.Tuple{&c.Block, &c.Predicate}.ReadFrom(r)
}

func (c canBreakEntry) WriteTo(w io.Writer) (int64, error) {
	return pk.Tuple{&c.Block, &c.Predicate}.WriteTo(w)
}

type attributeModifier struct {
	ID            pk.VarInt
	Operation     pk.Byte
	Amount        pk.Double
	UUID          optUUID
	Name          pk.String
	ShowInTooltip pk.Boolean
}

func (a *attributeModifier) ReadFrom(r io.Reader) (int64, error) {
	return pk.Tuple{&a.ID, &a.Operation, &a.Amount, &a.UUID, &a.Name, &a.ShowInTooltip}.ReadFrom(r)
}

func (a attributeModifier) WriteTo(w io.Writer) (int64, error) {
	return pk.Tuple{&a.ID, &a.Operation, &a.Amount, &a.UUID, &a.Name, &a.ShowInTooltip}.WriteTo(w)
}

type toolRule struct {
	Blocks         pk.String
	DamagePerBlock pk.Float
	Predicate      optNBT
}

func (t *toolRule) ReadFrom(r io.Reader) (int64, error) {
	return pk.Tuple{&t.Blocks, &t.DamagePerBlock, &t.Predicate}.ReadFrom(r)
}

func (t toolRule) WriteTo(w io.Writer) (int64, error) {
	return pk.Tuple{&t.Blocks, &t.DamagePerBlock, &t.Predicate}.WriteTo(w)
}

type effectInfo struct {
	ID          pk.VarInt
	Probability pk.Float
	Duration    pk.VarInt
	Amplifier   pk.VarInt
	Ambient     pk.Boolean
	Visible     pk.Boolean
	ShowIcon    pk.Boolean
}

func (e *effectInfo) ReadFrom(r io.Reader) (int64, error) {
	return pk.Tuple{&e.ID, &e.Probability, &e.Duration, &e.Amplifier, &e.Ambient, &e.Visible, &e.ShowIcon}.ReadFrom(r)
}

func (e effectInfo) WriteTo(w io.Writer) (int64, error) {
	return pk.Tuple{&e.ID, &e.Probability, &e.Duration, &e.Amplifier, &e.Ambient, &e.Visible, &e.ShowIcon}.WriteTo(w)
}

type foodComponent struct {
	Nutrition    pk.VarInt
	Saturation   pk.Float
	CanAlwaysEat pk.Boolean
	EatSeconds   pk.Float
	ConvertsTo   Item
	Effects      []foodEffect
}

type foodEffect struct {
	Effect      pk.VarInt
	Probability pk.Float
}

type potionComponent struct {
	PotionID    optVarInt
	CustomColor optInt
	Effects     []effectInfo
}

type stewEffect struct {
	ID       pk.VarInt
	Duration pk.VarInt
}

func (s *stewEffect) ReadFrom(r io.Reader) (int64, error) {
	return pk.Tuple{&s.ID, &s.Duration}.ReadFrom(r)
}

func (s stewEffect) WriteTo(w io.Writer) (int64, error) {
	return pk.Tuple{&s.ID, &s.Duration}.WriteTo(w)
}

type bookPage struct {
	Raw      pk.String
	Filtered optString
}

func (b *bookPage) ReadFrom(r io.Reader) (int64, error) {
	return pk.Tuple{&b.Raw, &b.Filtered}.ReadFrom(r)
}

func (b bookPage) WriteTo(w io.Writer) (int64, error) {
	return pk.Tuple{&b.Raw, &b.Filtered}.WriteTo(w)
}

type bookPage2 struct {
	Page  pk.String
	Extra optNBT
}

func (b *bookPage2) ReadFrom(r io.Reader) (int64, error) {
	return pk.Tuple{&b.Page, &b.Extra}.ReadFrom(r)
}

func (b bookPage2) WriteTo(w io.Writer) (int64, error) {
	return pk.Tuple{&b.Page, &b.Extra}.WriteTo(w)
}

type mapDecoration struct {
	Type     pk.String
	X        pk.Byte
	Y        pk.Byte
	Rotation pk.Byte
	Options  optNBT
}

func (m *mapDecoration) ReadFrom(r io.Reader) (int64, error) {
	return pk.Tuple{&m.Type, &m.X, &m.Y, &m.Rotation, &m.Options}.ReadFrom(r)
}

func (m mapDecoration) WriteTo(w io.Writer) (int64, error) {
	return pk.Tuple{&m.Type, &m.X, &m.Y, &m.Rotation, &m.Options}.WriteTo(w)
}

type trimComponent struct {
	Material        pk.String
	Pattern         pk.String
	ShowInInventory optBool
}

func readComponent(r io.Reader, id int32) (any, int64, error) {
	switch id {
	case 0, 37, 38, 39:
		var v nbtValue
		n, err := v.ReadFrom(r)
		return v, n, err
	case 1, 2, 3, 8, 13, 16, 26, 28, 36, 41:
		var v pk.VarInt
		n, err := v.ReadFrom(r)
		return v, n, err
	case 4, 14, 15, 17, 19, 21:
		return struct{}{}, 0, nil
	case 5, 6, 40, 42:
		var v pk.String
		n, err := v.ReadFrom(r)
		return v, n, err
	case 7, 10, 43:
		var v []pk.String
		n, err := pk.Array(&v).ReadFrom(r)
		return v, n, err
	case 9, 23:
		var v []enchantment
		n, err := pk.Array(&v).ReadFrom(r)
		return v, n, err
	case 11:
		var v []canBreakEntry
		n, err := pk.Array(&v).ReadFrom(r)
		return v, n, err
	case 12:
		var v []attributeModifier
		n, err := pk.Array(&v).ReadFrom(r)
		return v, n, err
	case 18:
		var v pk.Boolean
		n, err := v.ReadFrom(r)
		return v, n, err
	case 20:
		var v foodComponent
		n, err := pk.Tuple{&v.Nutrition, &v.Saturation, &v.CanAlwaysEat, &v.EatSeconds, &v.ConvertsTo, pk.Array(&v.Effects)}.ReadFrom(r)
		return v, n, err
	case 22:
		var v []toolRule
		n, err := pk.Array(&v).ReadFrom(r)
		return v, n, err
	case 24:
		var v pk.Int
		n, err := v.ReadFrom(r)
		return v, n, err
	case 25:
		var v pk.Byte
		n, err := v.ReadFrom(r)
		return v, n, err
	case 27:
		var v []mapDecoration
		n, err := pk.Array(&v).ReadFrom(r)
		return v, n, err
	case 29, 30:
		var v []Item
		n, err := pk.Array(&v).ReadFrom(r)
		return v, n, err
	case 31:
		var v potionComponent
		n, err := pk.Tuple{&v.PotionID, &v.CustomColor, pk.Array(&v.Effects)}.ReadFrom(r)
		return v, n, err
	case 32:
		var v []stewEffect
		n, err := pk.Array(&v).ReadFrom(r)
		return v, n, err
	case 33:
		var v []bookPage
		n, err := pk.Array(&v).ReadFrom(r)
		return v, n, err
	case 34:
		var v []bookPage2
		n, err := pk.Array(&v).ReadFrom(r)
		return v, n, err
	case 35:
		var v trimComponent
		n, err := pk.Tuple{&v.Material, &v.Pattern, &v.ShowInInventory}.ReadFrom(r)
		return v, n, err
	case 44:
		var v optNBT
		n, err := v.ReadFrom(r)
		return v, n, err
	}
	return nil, 0, fmt.Errorf("unknown component id %d", id)
}

func writeComponent(w io.Writer, id int32, v any) (int64, error) {
	switch id {
	case 0, 37, 38, 39:
		return v.(nbtValue).WriteTo(w)
	case 1, 2, 3, 8, 13, 16, 26, 28, 36, 41:
		return v.(pk.VarInt).WriteTo(w)
	case 4, 14, 15, 17, 19, 21:
		return 0, nil
	case 5, 6, 40, 42:
		return v.(pk.String).WriteTo(w)
	case 7, 10, 43:
		return pk.Array(v.([]pk.String)).WriteTo(w)
	case 9, 23:
		return pk.Array(v.([]enchantment)).WriteTo(w)
	case 11:
		return pk.Array(v.([]canBreakEntry)).WriteTo(w)
	case 12:
		return pk.Array(v.([]attributeModifier)).WriteTo(w)
	case 18:
		return v.(pk.Boolean).WriteTo(w)
	case 20:
		f := v.(foodComponent)
		return pk.Tuple{&f.Nutrition, &f.Saturation, &f.CanAlwaysEat, &f.EatSeconds, &f.ConvertsTo, pk.Array(f.Effects)}.WriteTo(w)
	case 22:
		return pk.Array(v.([]toolRule)).WriteTo(w)
	case 24:
		return v.(pk.Int).WriteTo(w)
	case 25:
		return v.(pk.Byte).WriteTo(w)
	case 27:
		return pk.Array(v.([]mapDecoration)).WriteTo(w)
	case 29, 30:
		return pk.Array(v.([]Item)).WriteTo(w)
	case 31:
		p := v.(potionComponent)
		return pk.Tuple{&p.PotionID, &p.CustomColor, pk.Array(p.Effects)}.WriteTo(w)
	case 32:
		return pk.Array(v.([]stewEffect)).WriteTo(w)
	case 33:
		return pk.Array(v.([]bookPage)).WriteTo(w)
	case 34:
		return pk.Array(v.([]bookPage2)).WriteTo(w)
	case 35:
		t := v.(trimComponent)
		return pk.Tuple{&t.Material, &t.Pattern, &t.ShowInInventory}.WriteTo(w)
	case 44:
		return v.(optNBT).WriteTo(w)
	}
	return 0, fmt.Errorf("unknown component id %d", id)
}
