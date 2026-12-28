package protocol

import (
	"encoding/hex"
	"log/slog"
)

// Router routes the incoming packets into the appropriate callbacks.
type Router struct {
	Log *slog.Logger

	OnOriginal func(sender PeerId, b []byte) error
	OnSplit    func(sender PeerId, seq, count, index SeqNum, b []byte) error
	OnReliable func(sender PeerId, seq SeqNum, b []byte) error

	OnCtrlACK func(sender PeerId, seqNum SeqNum) error

	OnCtrlSetPeerId func(sender PeerId, newPeerId PeerId) error
	OnCtrlPing      func(sender PeerId) error
	OnCtrlDisco     func(sender PeerId) error
}

// Handle calls the correct router callback, if it is not nil, for the incoming packet.
func (s Router) Handle(sender PeerId, b []byte) error {
	s.Log.Debug("handling", "packet", hex.EncodeToString(b))

	if len(b) > SizeofPacket {
		return ErrPacketTooLarge
	}

	packetType, b, err := ShiftUint[PacketType](b)
	if err != nil {
		return err
	}

	s.Log.Debug("handling", "packetType", packetType)

	switch packetType {
	case PacketTypeControl:
		controlType, b, err := ShiftUint[ControlType](b)
		if err != nil {
			return err
		}
		s.Log.Debug("handling", "controlType", controlType)
		switch controlType {
		case ControlTypeACK:
			seq, _, err := ShiftUint[SeqNum](b)
			if err != nil {
				return err
			}
			s.Log.Debug("handling", "seqNum", seq)
			s.Log.Debug("calling", "OnCtrlACK", s.OnCtrlACK != nil)
			if s.OnCtrlACK != nil {
				return s.OnCtrlACK(sender, seq)
			}
		case ControlTypeSetPeerId:
			peerId, _, err := ShiftUint[PeerId](b)
			if err != nil {
				return err
			}
			s.Log.Debug("handling", "peerId", peerId)
			s.Log.Debug("calling", "OnCtrlSetPeerId", s.OnCtrlSetPeerId != nil)
			if s.OnCtrlSetPeerId != nil {
				return s.OnCtrlSetPeerId(sender, peerId)
			}
		case ControlTypePing:
			s.Log.Debug("calling", "OnCtrlPing", s.OnCtrlPing != nil)
			if s.OnCtrlPing != nil {
				return s.OnCtrlPing(sender)
			}
		case ControlTypeDisco:
			s.Log.Debug("calling", "OnCtrlDisco", s.OnCtrlDisco != nil)
			if s.OnCtrlDisco != nil {
				return s.OnCtrlDisco(sender)
			}
		default:
			return ErrInvalidControlType
		}
	case PacketTypeOriginal:
		s.Log.Debug("calling", "OnOriginal", s.OnOriginal != nil)
		if s.OnOriginal != nil {
			return s.OnOriginal(sender, b)
		}
	case PacketTypeReliable:
		seq, b, err := ShiftUint[SeqNum](b)
		if err != nil {
			return err
		}
		s.Log.Debug("handling", "seqNum", seq)
		s.Log.Debug("calling", "OnReliable", s.OnReliable != nil)
		if s.OnReliable != nil {
			return s.OnReliable(sender, seq, b)
		}
	case PacketTypeSplit:
		seq, b, err := ShiftUint[SeqNum](b)
		if err != nil {
			return err
		}
		count, b, err := ShiftUint[SeqNum](b)
		if err != nil {
			return err
		}
		index, b, err := ShiftUint[SeqNum](b)
		if err != nil {
			return err
		}
		s.Log.Debug("handling", "seqNum", seq, "count", count, "index", index)
		s.Log.Debug("calling", "OnSplit", s.OnSplit != nil)
		if s.OnSplit != nil {
			return s.OnSplit(sender, seq, count, index, b)
		}
	default:
		return ErrInvalidPacketType
	}
	return nil
}
