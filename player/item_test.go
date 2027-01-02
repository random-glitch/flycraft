package player

import (
	"bytes"
	"testing"

	pk "github.com/Tnze/go-mc/net/packet"
)

// TestItemRealBytes decodes Slot encodings captured from the live server.
// A Slot is: count VarInt (0 means empty, nothing follows), id VarInt,
// number of added components VarInt, number of removed components VarInt,
// then the added ones and the removed ones. There is no present bool.
func TestItemRealBytes(t *testing.T) {
	for _, tc := range []struct {
		name  string
		bytes []byte
		id    int32
		count int
		empty bool
	}{
		// Dirt from the server: 01 1c 00 00 = count 1, id 28, 0 added, 0 removed.
		{"dirt", []byte{0x01, 0x1c, 0x00, 0x00}, 28, 1, false},
		// Wooden pickaxe from the server: 01 b4 06 00 00 = count 1, id 820.
		{"wooden_pickaxe", []byte{0x01, 0xb4, 0x06, 0x00, 0x00}, 820, 1, false},
		// Empty slot: a single zero count, nothing follows.
		{"empty", []byte{0x00}, 0, 0, true},
	} {
		var it Item
		if _, err := it.ReadFrom(bytes.NewReader(tc.bytes)); err != nil {
			t.Fatalf("%s: decode: %v", tc.name, err)
		}
		if it.ID != tc.id || it.Count != tc.count || it.Present() == tc.empty {
			t.Fatalf("%s: got id %d count %d present %v, want id %d count %d empty %v",
				tc.name, it.ID, it.Count, it.Present(), tc.id, tc.count, tc.empty)
		}
		if tc.empty {
			continue
		}
		if got := it.Name(); got != tc.name {
			t.Fatalf("%s: Name() %q, want %q", tc.name, got, tc.name)
		}
		// Re-encoding must reproduce the exact bytes the server sent.
		var buf bytes.Buffer
		if _, err := it.WriteTo(&buf); err != nil {
			t.Fatalf("%s: encode: %v", tc.name, err)
		}
		if !bytes.Equal(buf.Bytes(), tc.bytes) {
			t.Fatalf("%s: re-encoded % x, want % x", tc.name, buf.Bytes(), tc.bytes)
		}
	}
}

// TestItemDamageComponent round-trips a used pickaxe carrying a damage
// component (id 3, a VarInt). The server sends used tools this way.
func TestBlockStateCommand(t *testing.T) {
	for _, tc := range []struct {
		state int
		want  string
	}{
		{0, "minecraft:air"},
		{8, "minecraft:grass_block[snowy=true]"},
		{9, "minecraft:grass_block[snowy=false]"},
		{130, "minecraft:oak_log[axis=x]"},
		{131, "minecraft:oak_log[axis=y]"},
		{248, "minecraft:oak_leaves[distance=3,persistent=false,waterlogged=false]"},
		{264, "minecraft:oak_leaves[distance=7,persistent=false,waterlogged=false]"},
		{332, "minecraft:jungle_leaves[distance=3,persistent=false,waterlogged=false]"},
		{348, "minecraft:jungle_leaves[distance=7,persistent=false,waterlogged=false]"},
		{2005, "minecraft:short_grass"},
		{6864, "minecraft:vine[east=false,north=false,south=true,up=false,west=false]"},
	} {
		got, ok := BlockStateCommand(tc.state)
		if !ok || got != tc.want {
			t.Errorf("state %d: got %q, %v; want %q", tc.state, got, ok, tc.want)
		}
	}
}

func TestItemDamageComponent(t *testing.T) {
	// count 1, id 820, 1 added, 0 removed, component id 3, value 5.
	want := []byte{0x01, 0xb4, 0x06, 0x01, 0x00, 0x03, 0x05}
	it := Item{ID: itemByName["wooden_pickaxe"], Count: 1,
		components: []componentData{{id: 3, v: pk.VarInt(5)}}}
	var buf bytes.Buffer
	if _, err := it.WriteTo(&buf); err != nil {
		t.Fatalf("encode: %v", err)
	}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Fatalf("encoded % x, want % x", buf.Bytes(), want)
	}
	var got Item
	if _, err := got.ReadFrom(bytes.NewReader(want)); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.ID != 820 || got.Count != 1 || got.Damage() != 5 {
		t.Fatalf("decoded %+v damage %d, want id 820 count 1 damage 5", got, got.Damage())
	}
}
