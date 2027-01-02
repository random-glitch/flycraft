package player

import (
	"bytes"
	"io"

	"github.com/Tnze/go-mc/nbt"
	pk "github.com/Tnze/go-mc/net/packet"
	"github.com/google/uuid"
)

type Entity struct {
	ID   int32
	Kind int32
	UUID string
	Pos  [3]float64
	Vel  [3]float64
	Item *Item
}

type entityInfo struct {
	kind int32
	uuid string
	pos  [3]float64
	vel  [3]float64
	item *Item
}

func (s *Session) Entities() []Entity {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Entity, 0, len(s.entities))
	for id, e := range s.entities {
		var item *Item
		if e.item != nil {
			copy := *e.item
			item = &copy
		}
		out = append(out, Entity{ID: id, Kind: e.kind, UUID: e.uuid, Pos: e.pos, Vel: e.vel, Item: item})
	}
	return out
}

func (s *Session) addEntityLocked(p pk.Packet) error {
	var id pk.VarInt
	var entityUUID pk.UUID
	var kind pk.VarInt
	var x, y, z pk.Double
	var pitch, yaw, headPitch pk.Byte
	var data pk.VarInt
	var vx, vy, vz pk.Short
	if err := p.Scan(&id, &entityUUID, &kind, &x, &y, &z, &pitch, &yaw, &headPitch, &data, &vx, &vy, &vz); err != nil {
		return err
	}
	if int32(id) == s.entity {
		return nil
	}
	s.entities[int32(id)] = entityInfo{
		kind: int32(kind),
		uuid: uuid.UUID(entityUUID).String(),
		pos:  [3]float64{float64(x), float64(y), float64(z)},
		vel:  [3]float64{float64(vx) / 8000, float64(vy) / 8000, float64(vz) / 8000},
	}
	return nil
}

func (s *Session) removeEntitiesLocked(p pk.Packet) error {
	var ids []pk.VarInt
	if err := p.Scan(pk.Array(&ids)); err != nil {
		return err
	}
	for _, id := range ids {
		delete(s.entities, int32(id))
	}
	return nil
}

func (s *Session) moveEntityPosLocked(p pk.Packet) error {
	var id pk.VarInt
	var x, y, z pk.Short
	var onGround pk.Boolean
	if err := p.Scan(&id, &x, &y, &z, &onGround); err != nil {
		return err
	}
	e, ok := s.entities[int32(id)]
	if !ok {
		return nil
	}
	e.pos = [3]float64{
		e.pos[0] + float64(x)/4096,
		e.pos[1] + float64(y)/4096,
		e.pos[2] + float64(z)/4096,
	}
	s.entities[int32(id)] = e
	return nil
}

func (s *Session) moveEntityPosRotLocked(p pk.Packet) error {
	var id pk.VarInt
	var x, y, z pk.Short
	var yaw, pitch pk.Byte
	var onGround pk.Boolean
	if err := p.Scan(&id, &x, &y, &z, &yaw, &pitch, &onGround); err != nil {
		return err
	}
	e, ok := s.entities[int32(id)]
	if !ok {
		return nil
	}
	e.pos = [3]float64{
		e.pos[0] + float64(x)/4096,
		e.pos[1] + float64(y)/4096,
		e.pos[2] + float64(z)/4096,
	}
	s.entities[int32(id)] = e
	return nil
}

func (s *Session) moveEntityRotLocked(p pk.Packet) error {
	var id pk.VarInt
	var yaw, pitch pk.Byte
	var onGround pk.Boolean
	if err := p.Scan(&id, &yaw, &pitch, &onGround); err != nil {
		return err
	}
	return nil
}

func (s *Session) entityMotionOtherLocked(p pk.Packet) error {
	var id pk.VarInt
	var x, y, z pk.Short
	if err := p.Scan(&id, &x, &y, &z); err != nil {
		return err
	}
	e, ok := s.entities[int32(id)]
	if !ok {
		return nil
	}
	e.vel = [3]float64{float64(x) / 8000, float64(y) / 8000, float64(z) / 8000}
	s.entities[int32(id)] = e
	return nil
}

func (s *Session) setEntityDataLocked(p pk.Packet) error {
	var id pk.VarInt
	if err := p.Scan(&id); err != nil {
		return err
	}
	e, ok := s.entities[int32(id)]
	if !ok {
		return nil
	}
	r := bytes.NewReader(p.Data)
	if _, err := id.ReadFrom(r); err != nil {
		return err
	}
	for r.Len() > 0 {
		key, err := r.ReadByte()
		if err != nil || key == 255 {
			return nil
		}
		var typ pk.VarInt
		if _, err := typ.ReadFrom(r); err != nil {
			return nil
		}
		if key == 8 && int32(typ) == 7 {
			var item Item
			if _, err := item.ReadFrom(r); err != nil {
				return nil
			}
			e.item = &item
			s.entities[int32(id)] = e
			return nil
		}
		if err := skipMetadata(r, int32(typ)); err != nil {
			return nil
		}
	}
	return nil
}

func skipMetadata(r io.Reader, typ int32) error {
	switch typ {
	case 0:
		var v pk.Byte
		_, err := v.ReadFrom(r)
		return err
	case 1, 12, 14, 21, 22, 24, 27, 28:
		var v pk.VarInt
		_, err := v.ReadFrom(r)
		return err
	case 2:
		var v pk.VarLong
		_, err := v.ReadFrom(r)
		return err
	case 3:
		var v pk.Float
		_, err := v.ReadFrom(r)
		return err
	case 4:
		var v pk.String
		_, err := v.ReadFrom(r)
		return err
	case 5, 16:
		return skipNBT(r)
	case 6:
		return skipOptionalNBT(r)
	case 7:
		var v Item
		_, err := v.ReadFrom(r)
		return err
	case 8:
		var v pk.Boolean
		_, err := v.ReadFrom(r)
		return err
	case 9:
		var v [3]pk.Float
		_, err := pk.Tuple{&v[0], &v[1], &v[2]}.ReadFrom(r)
		return err
	case 10:
		_, err := io.CopyN(io.Discard, r, 8)
		return err
	case 11:
		var present pk.Boolean
		if _, err := present.ReadFrom(r); err != nil || !bool(present) {
			return err
		}
		_, err := io.CopyN(io.Discard, r, 8)
		return err
	case 13:
		var present pk.Boolean
		if _, err := present.ReadFrom(r); err != nil || !bool(present) {
			return err
		}
		_, err := io.CopyN(io.Discard, r, 16)
		return err
	case 15, 20:
		var present pk.Boolean
		if _, err := present.ReadFrom(r); err != nil || !bool(present) {
			return err
		}
		var v pk.VarInt
		_, err := v.ReadFrom(r)
		return err
	case 19:
		var v [3]pk.VarInt
		_, err := pk.Tuple{&v[0], &v[1], &v[2]}.ReadFrom(r)
		return err
	case 25:
		var present pk.Boolean
		if _, err := present.ReadFrom(r); err != nil || !bool(present) {
			return err
		}
		var v pk.String
		_, err := v.ReadFrom(r)
		return err
	case 29:
		var v [3]pk.Float
		_, err := pk.Tuple{&v[0], &v[1], &v[2]}.ReadFrom(r)
		return err
	case 30:
		var v [4]pk.Float
		_, err := pk.Tuple{&v[0], &v[1], &v[2], &v[3]}.ReadFrom(r)
		return err
	}
	return io.ErrUnexpectedEOF
}

func skipNBT(r io.Reader) error {
	var raw nbt.RawMessage
	decoder := nbt.NewDecoder(r)
	decoder.NetworkFormat(true)
	_, err := decoder.Decode(&raw)
	return err
}

func skipOptionalNBT(r io.Reader) error {
	var present pk.Boolean
	if _, err := present.ReadFrom(r); err != nil || !bool(present) {
		return err
	}
	return skipNBT(r)
}
