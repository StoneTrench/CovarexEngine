package protocol

import (
	"errors"
	"fmt"
)

var (
	ErrPacketTooLarge    = errors.New("packet was too large")
	ErrPacketTooSmall    = errors.New("packet was too small")
	ErrInvalidProtocolId = errors.New("invalid protocol id")

	ErrInvalidPacketType  = errors.New("invalid packet type")
	ErrInvalidControlType = errors.New("invalid control type")

	ErrChunkCountTooSmall = errors.New("chunk count was too small")
	ErrChunkCountTooLarge = errors.New("chunk count was too large")
	ErrChunkCountMismatch = errors.New("chunk count mismatch")
	ErrChunkIndexTooLarge = errors.New("chunk index was too large")
)

type PacketType uint8
type ControlType uint8
type PeerId uint16
type SeqNum uint16
type ChannelId uint8

const (
	PacketTypeInvalid PacketType = iota

	PacketTypeControl
	PacketTypeOriginal
	PacketTypeSplit
	PacketTypeReliable
)
const (
	ControlTypeInvalid ControlType = iota

	ControlTypeACK
	ControlTypeSetPeerId
	ControlTypePing
	ControlTypeDisco
)
const (
	PeerIdConnecting PeerId = iota
	PeerIdServer

	PeerIdMaxReserved = PeerIdServer
)

func (t PacketType) String() string {
	switch t {
	case PacketTypeControl:
		return "control"
	case PacketTypeOriginal:
		return "original"
	case PacketTypeSplit:
		return "split"
	case PacketTypeReliable:
		return "reliable"
	default:
		return "invalid"
	}
}
func (t ControlType) String() string {
	switch t {
	case ControlTypeACK:
		return "acknowledged"
	case ControlTypeSetPeerId:
		return "setpeerid"
	case ControlTypePing:
		return "ping"
	case ControlTypeDisco:
		return "disconnect"
	default:
		return "invalid"
	}
}
func (t PeerId) String() string {
	switch t {
	case PeerIdConnecting:
		return "connecting"
	case PeerIdServer:
		return "server"
	default:
		return fmt.Sprintf("p%d", t)
	}
}
