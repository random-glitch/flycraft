package player

import (
	"fmt"
	"io"

	"github.com/Tnze/go-mc/bot"
	"github.com/Tnze/go-mc/chat"
	"github.com/Tnze/go-mc/data/packetid"
	"github.com/Tnze/go-mc/level"
	pk "github.com/Tnze/go-mc/net/packet"
)

const (
	packetIDServerboundPlayerCommand        = packetid.ServerboundPlayerCommand
	packetIDServerboundMovePlayerPosRot     = packetid.ServerboundMovePlayerPosRot
	packetIDServerboundMovePlayerPos        = packetid.ServerboundMovePlayerPos
	packetIDServerboundMovePlayerRot        = packetid.ServerboundMovePlayerRot
	packetIDServerboundMovePlayerStatusOnly = packetid.ServerboundMovePlayerStatusOnly
	packetIDServerboundAcceptTeleportation  = packetid.ServerboundAcceptTeleportation
	packetIDServerboundClientCommand        = packetid.ServerboundClientCommand
	packetIDServerboundChunkBatchReceived   = packetid.ServerboundChunkBatchReceived
)

// attach listens for every play packet. Login and respawn run after go-mc's basic player has filled in its fields.
func (s *Session) attach(client *bot.Client) {
	for id := 0; id < int(packetid.ClientboundPacketIDGuard); id++ {
		priority := 0
		if id == int(packetid.ClientboundLogin) || id == int(packetid.ClientboundRespawn) {
			priority = -1
		}
		client.Events.AddListener(bot.PacketHandler{
			ID: packetid.ClientboundPacketID(id), Priority: priority, F: s.handle,
		})
	}
}

func (s *Session) handleLocked(p pk.Packet) error {
	switch packetid.ClientboundPacketID(p.ID) {
	case packetid.ClientboundLogin, packetid.ClientboundRespawn:
		return s.spawnFromClientLocked()
	case packetid.ClientboundPlayerPosition:
		return s.playerPositionLocked(p)
	case packetid.ClientboundTeleportEntity:
		return s.teleportEntityLocked(p)
	case packetid.ClientboundSetEntityMotion:
		return s.entityMotionLocked(p)
	case packetid.ClientboundExplode:
		return s.explodeLocked(p)
	case packetid.ClientboundSetHealth:
		return s.setHealthLocked(p)
	case packetid.ClientboundBlockUpdate:
		var pos pk.Position
		var state pk.VarInt
		if err := p.Scan(&pos, &state); err != nil {
			return err
		}
		s.world.SetState(pos.X, pos.Y, pos.Z, int(state))
		s.opBlockLocked(pos, int(state))
	case packetid.ClientboundSectionBlocksUpdate:
		return s.sectionBlocksLocked(p)
	case packetid.ClientboundLevelChunkWithLight:
		chunk := level.EmptyChunk(s.height / 16)
		var pos level.ChunkPos
		if err := p.Scan(&pos, chunk); err != nil {
			return err
		}
		s.world.SetColumn(int(pos[0]), int(pos[1]), chunk)
	case packetid.ClientboundForgetLevelChunk:
		var z, x pk.Int
		if err := p.Scan(&z, &x); err != nil {
			return err
		}
		s.world.DropColumn(int(x), int(z))
	case packetid.ClientboundChunkBatchFinished:
		return s.write(pk.Marshal(packetIDServerboundChunkBatchReceived, pk.Float(20)))
	case packetid.ClientboundDisconnect:
		var reason chat.Message
		if err := p.Scan(&reason); err != nil {
			return err
		}
		s.disconnected = true
		s.kickReason = reason.String()
		s.opDisconnectLocked()
		return bot.DisconnectErr(reason)
	case packetid.ClientboundAddEntity:
		return s.addEntityLocked(p)
	case packetid.ClientboundRemoveEntities:
		return s.removeEntitiesLocked(p)
	case packetid.ClientboundMoveEntityPos:
		return s.moveEntityPosLocked(p)
	case packetid.ClientboundMoveEntityPosRot:
		return s.moveEntityPosRotLocked(p)
	case packetid.ClientboundMoveEntityRot:
		return s.moveEntityRotLocked(p)
	case packetid.ClientboundSetEntityData:
		return s.setEntityDataLocked(p)
	case packetid.ClientboundSetCarriedItem:
		return s.setCarriedItemLocked(p)
	case packetid.ClientboundContainerSetContent:
		return s.containerSetContentLocked(p)
	case packetid.ClientboundContainerSetSlot:
		return s.containerSetSlotLocked(p)
	case packetid.ClientboundContainerClose:
		return s.containerCloseLocked(p)
	case packetid.ClientboundOpenScreen:
		return s.openScreenLocked(p)
	case packetid.ClientboundBlockChangedAck:
		return s.blockChangedAckLocked(p)
	}
	return nil
}

// setCarriedItemLocked follows the server's hotbar selection.
func (s *Session) setCarriedItemLocked(p pk.Packet) error {
	var slot pk.Byte
	if err := p.Scan(&slot); err != nil {
		return err
	}
	if slot >= 0 && slot <= localHotbarMax {
		s.hotbar = int(slot)
	}
	return nil
}

func (s *Session) containerCloseLocked(p pk.Packet) error {
	var windowID pk.Byte
	if err := p.Scan(&windowID); err != nil {
		return err
	}
	if int(windowID) == s.windowID {
		s.windowID = 0
		s.windowState = 0
		s.windowReady = false
		s.grid = [9]*Item{}
		s.result = nil
	}
	s.signalLocked()
	return nil
}

func (s *Session) openScreenLocked(p pk.Packet) error {
	var windowID pk.VarInt
	var menuType pk.VarInt
	// The title (a chat component) is display-only; skip its bytes rather
	// than decode them, so a malformed component cannot block the window.
	if err := p.Scan(&windowID, &menuType); err != nil {
		return err
	}
	s.windowID = int(windowID)
	s.windowState = 0
	s.windowReady = false
	s.grid = [9]*Item{}
	s.result = nil
	s.signalLocked()
	return nil
}

func (s *Session) blockChangedAckLocked(p pk.Packet) error {
	var seq pk.VarInt
	if err := p.Scan(&seq); err != nil {
		return err
	}
	s.opAckLocked(int32(seq))
	return nil
}

func (s *Session) spawnFromClientLocked() error {
	if s.client == nil || s.basicPlayer == nil {
		return nil
	}
	dimension := s.client.Registries.DimensionType.GetByID(s.basicPlayer.DimensionType)
	if dimension == nil {
		return fmt.Errorf("player: dimension type %d is not registered", s.basicPlayer.DimensionType)
	}
	return s.spawnLocked(int32(s.basicPlayer.EID), int(dimension.MinY), int(dimension.Height))
}

func (s *Session) playerPositionLocked(p pk.Packet) error {
	var x, y, z pk.Double
	var yaw, pitch pk.Float
	var flags pk.Byte
	var id pk.VarInt
	if err := p.Scan(&x, &y, &z, &yaw, &pitch, &flags, &id); err != nil {
		return err
	}
	coordinates := [3]pk.Double{x, y, z}
	relative := [3]bool{flags&1 != 0, flags&2 != 0, flags&4 != 0}
	var position [3]float64
	for i := range coordinates {
		if relative[i] {
			position[i] = s.mover.Pos[i] + float64(coordinates[i])
		} else {
			position[i] = float64(coordinates[i])
			s.mover.Vel[i] = 0
		}
	}
	newYaw := float64(yaw)
	newPitch := float64(pitch)
	if flags&8 != 0 {
		newYaw += s.currentYaw
	}
	if flags&16 != 0 {
		newPitch += s.currentPitch
	}
	s.mover.Pos = position
	s.currentYaw, s.currentPitch = newYaw, newPitch
	s.placed = true
	s.settle = true
	if s.skipCorrection {
		s.skipCorrection = false
	} else {
		s.corrections++
	}
	if err := s.write(pk.Marshal(packetIDServerboundAcceptTeleportation, id)); err != nil {
		return err
	}
	if err := s.write(pk.Marshal(packetIDServerboundMovePlayerPosRot,
		pk.Double(position[0]), pk.Double(position[1]), pk.Double(position[2]),
		pk.Float(newYaw), pk.Float(newPitch), pk.Boolean(false))); err != nil {
		return err
	}
	s.lastSentPos = position
	s.lastSentYaw, s.lastSentPitch = float32(newYaw), float32(newPitch)
	s.lastSentGround = false
	s.hasSentPosition = true
	s.sendCounter = 0
	return nil
}

func (s *Session) teleportEntityLocked(p pk.Packet) error {
	var entityID pk.VarInt
	var x, y, z pk.Double
	var yaw, pitch pk.Byte
	var onGround pk.Boolean
	if err := p.Scan(&entityID, &x, &y, &z, &yaw, &pitch, &onGround); err != nil {
		return err
	}
	if int32(entityID) == s.entity {
		return nil
	}
	e, ok := s.entities[int32(entityID)]
	if !ok {
		return nil
	}
	e.pos = [3]float64{float64(x), float64(y), float64(z)}
	s.entities[int32(entityID)] = e
	return nil
}

func (s *Session) entityMotionLocked(p pk.Packet) error {
	var id pk.VarInt
	var x, y, z pk.Short
	if err := p.Scan(&id, &x, &y, &z); err != nil {
		return err
	}
	if int32(id) == s.entity {
		s.mover.Vel = [3]float64{float64(x) / 8000, float64(y) / 8000, float64(z) / 8000}
		return nil
	}
	return s.entityMotionOtherLocked(p)
}

// explodeBlock is the three unsigned bytes between the explosion's block count and its velocity push.
type explodeBlock [3]pk.Byte

func (b *explodeBlock) ReadFrom(r io.Reader) (int64, error) {
	return pk.Tuple{&b[0], &b[1], &b[2]}.ReadFrom(r)
}

func (s *Session) explodeLocked(p pk.Packet) error {
	var x, y, z pk.Double
	var power pk.Float
	var blocks []explodeBlock
	var pushX, pushY, pushZ pk.Float
	if err := p.Scan(&x, &y, &z, &power, pk.Array(&blocks), &pushX, &pushY, &pushZ); err != nil {
		return err
	}
	s.mover.Vel[0] += float64(pushX)
	s.mover.Vel[1] += float64(pushY)
	s.mover.Vel[2] += float64(pushZ)
	return nil
}

func (s *Session) setHealthLocked(p pk.Packet) error {
	var health pk.Float
	var food pk.VarInt
	var saturation pk.Float
	if err := p.Scan(&health, &food, &saturation); err != nil {
		return err
	}
	s.health, s.food = float64(health), int(food)
	if health <= 0 {
		s.alive = false
		s.opDeathLocked()
		if !s.deathReported {
			s.deathReported = true
			s.deaths++
			if err := s.write(pk.Marshal(packetIDServerboundClientCommand, pk.VarInt(0))); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Session) sectionBlocksLocked(p pk.Packet) error {
	var packed pk.Long
	var changes []pk.VarLong
	if err := p.Scan(&packed, pk.Array(&changes)); err != nil {
		return err
	}
	x := signedSection(uint64(packed), 42, 22)
	z := signedSection(uint64(packed), 20, 22)
	y := signedSection(uint64(packed), 0, 20)
	for _, change := range changes {
		v := int64(change)
		state := int(v >> 12)
		pos := pk.Position{
			X: int(x)*16 + int((v>>8)&15),
			Y: int(y)*16 + int(v&15),
			Z: int(z)*16 + int((v>>4)&15),
		}
		s.world.SetState(pos.X, pos.Y, pos.Z, state)
		s.opBlockLocked(pos, state)
	}
	return nil
}

func signedSection(value uint64, shift, bits uint) int64 {
	mask := (uint64(1) << bits) - 1
	v := int64((value >> shift) & mask)
	sign := int64(1) << (bits - 1)
	if v&sign != 0 {
		v -= int64(1) << bits
	}
	return v
}
