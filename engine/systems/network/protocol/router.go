package protocol

import (
	"fmt"

	"github.com/StoneTrench/CovarexEngine/engine/systems/network/protocol/packet"
	"github.com/StoneTrench/CovarexEngine/engine/systems/network/protocol/reliable"
)

// Router routes the incoming packets into the appropriate callbacks.
type Router struct {
	FnOriginal func(c ChannelId, p PeerId, b []byte) error
	FnSplit    func(c ChannelId, p PeerId, seq, count, index SeqNum, b []byte) error
	FnReliable func(c ChannelId, p PeerId, seq SeqNum, b []byte) error

	FnCtrlACK func(c ChannelId, p PeerId, seq SeqNum) error

	FnCtrlSetPeerId func(c ChannelId, p, new PeerId) error
	FnCtrlPing      func(c ChannelId, p PeerId) error
	FnCtrlDisco     func(c ChannelId, p PeerId) error
}

// Handle calls the correct router callback, if it is not nil, for the incoming packet.
func (s Router) Handle(b *packet.PacketBuf) error {
	if b.Len() > SizeofPacket {
		return ErrPacketTooLarge
	}

	protId, err := packet.Consume[uint32](b)
	if err != nil {
		return err
	}
	if protId != ProtocolId {
		return ErrInvalidProtocolId
	}
	c, err := packet.Consume[ChannelId](b)
	if err != nil {
		return err
	}
	p, err := packet.Consume[PeerId](b)
	if err != nil {
		return err
	}
	packetType, err := packet.Consume[PacketType](b)
	if err != nil {
		return err
	}

	switch packetType {
	case PacketTypeControl:
		return s.onControl(c, p, b)
	case PacketTypeOriginal:
		return s.onOriginal(c, p, b)
	case PacketTypeReliable:
		return s.onReliable(c, p, b)
	case PacketTypeSplit:
		return s.onSplit(c, p, b)
	}
	return ErrInvalidPacketType
}

func (s Router) onOriginal(c ChannelId, p PeerId, b *packet.PacketBuf) error {
	if s.FnOriginal == nil {
		return reliable.ErrNilCallback
	}
	err := s.FnOriginal(c, p, b.ConsumeRemaining())
	if err != nil {
		return fmt.Errorf("callback failed: %w", err)
	}
	return nil
}
func (s Router) onSplit(c ChannelId, p PeerId, b *packet.PacketBuf) error {
	if s.FnSplit == nil {
		return reliable.ErrNilCallback
	}
	seq, err := packet.Consume[SeqNum](b)
	if err != nil {
		return err
	}
	count, err := packet.Consume[SeqNum](b)
	if err != nil {
		return err
	}
	index, err := packet.Consume[SeqNum](b)
	if err != nil {
		return err
	}
	err = s.FnSplit(c, p, seq, count, index, b.ConsumeRemaining())
	if err != nil {
		return fmt.Errorf("callback failed: %w", err)
	}
	return nil
}
func (s Router) onReliable(c ChannelId, p PeerId, b *packet.PacketBuf) error {
	if s.FnReliable == nil {
		return reliable.ErrNilCallback
	}
	seq, err := packet.Consume[SeqNum](b)
	if err != nil {
		return err
	}
	err = s.FnReliable(c, p, seq, b.ConsumeRemaining())
	if err != nil {
		return fmt.Errorf("callback failed: %w", err)
	}
	return nil
}
func (s Router) onControl(c ChannelId, p PeerId, b *packet.PacketBuf) error {
	controlType, err := packet.Consume[ControlType](b)
	if err != nil {
		return err
	}
	switch controlType {
	case ControlTypeACK:
		return s.onControlAck(c, p, b)
	case ControlTypeSetPeerId:
		return s.onControlSetPeerId(c, p, b)
	case ControlTypePing:
		return s.onControlPing(c, p, b)
	case ControlTypeDisco:
		return s.onControlDisco(c, p, b)
	}
	return ErrInvalidControlType
}

func (s Router) onControlAck(c ChannelId, p PeerId, b *packet.PacketBuf) error {
	if s.FnCtrlACK == nil {
		return reliable.ErrNilCallback
	}
	seq, err := packet.Consume[SeqNum](b)
	if err != nil {
		return err
	}
	err = s.FnCtrlACK(c, p, seq)
	if err != nil {
		return fmt.Errorf("callback failed: %w", err)
	}
	return nil
}
func (s Router) onControlSetPeerId(c ChannelId, p PeerId, b *packet.PacketBuf) error {
	if s.FnCtrlSetPeerId == nil {
		return reliable.ErrNilCallback
	}
	peerId, err := packet.Consume[PeerId](b)
	if err != nil {
		return err
	}
	err = s.FnCtrlSetPeerId(c, p, peerId)
	if err != nil {
		return fmt.Errorf("callback failed: %w", err)
	}
	return nil
}
func (s Router) onControlPing(c ChannelId, p PeerId, b *packet.PacketBuf) error {
	if s.FnCtrlPing == nil {
		return reliable.ErrNilCallback
	}
	if b.Len() > 0 {
		return ErrPacketTooLarge
	}
	err := s.FnCtrlPing(c, p)
	if err != nil {
		return fmt.Errorf("callback failed: %w", err)
	}
	return nil
}
func (s Router) onControlDisco(c ChannelId, p PeerId, b *packet.PacketBuf) error {
	if s.FnCtrlDisco == nil {
		return reliable.ErrNilCallback
	}
	if b.Len() > 0 {
		return ErrPacketTooLarge
	}
	err := s.FnCtrlDisco(c, p)
	if err != nil {
		return fmt.Errorf("callback failed: %w", err)
	}
	return nil
}
