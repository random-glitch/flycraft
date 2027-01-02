package player

import (
	"github.com/Tnze/go-mc/data/packetid"
	pk "github.com/Tnze/go-mc/net/packet"
	"testing"
)

func TestItemEntityMetadata(t *testing.T) {
	s, _ := placedChan(t)
	check(t, s.handle(addEntity(43, 37, 1.5, 64, 1.5, 0, 0, 0)))
	var pb pk.Builder
	pb.WriteField(pk.VarInt(43))
	pb.WriteField(pk.Byte(8))
	pb.WriteField(pk.VarInt(7))
	pb.WriteField(&Item{ID: itemByName["cobblestone"], Count: 1})
	pb.WriteField(pk.Byte(9))
	pb.WriteField(pk.VarInt(1))
	pb.WriteField(pk.VarInt(0))
	pb.WriteField(pk.Byte(10))
	pb.WriteField(pk.VarInt(1))
	pb.WriteField(pk.VarInt(0))
	pb.WriteField(pk.Byte(11))
	pb.WriteField(pk.VarInt(8))
	pb.WriteField(pk.Boolean(false))
	pb.WriteField(pk.Byte(12))
	pb.WriteField(pk.VarInt(13))
	pb.WriteField(pk.Boolean(false))
	pb.WriteField(pk.Byte(-1))
	p := pb.Packet(int32(packetid.ClientboundSetEntityData))
	if err := s.handle(p); err != nil {
		t.Fatalf("handle: %v", err)
	}
	for _, e := range s.Entities() {
		if e.ID == 43 {
			if e.Item == nil || e.Item.Name() != "cobblestone" {
				t.Fatalf("item entity %v, want cobblestone", e)
			}
			return
		}
	}
	t.Fatalf("entity 43 not found in %v", s.Entities())
}
