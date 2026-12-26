package protocol

// Router routes the incoming packets into the appropriate callbacks.
type Router struct {
	OnOriginal func(sender PeerId, b []byte) error
	OnSplit    func(sender PeerId, seq, count, index SeqNum, b []byte) error
	OnReliable func(sender PeerId, seq SeqNum, b []byte) error

	OnCtrlACK  func(sender PeerId, seqNum SeqNum) error

	OnCtrlSetPeerId func(sender PeerId, newPeerId PeerId) error
	OnCtrlPing      func(sender PeerId) error
	OnCtrlDisco     func(sender PeerId) error
}

// Handle calls the correct callback if it is not nil, based on the incoming packet.
func (s *Router) Handle(sender PeerId, b []byte) error {
	if len(b) > SizeofPacket {
		return ErrPacketTooLarge
	}

	packetType, b, err := ShiftUint[PacketType](b)
	if err != nil {
		return err
	}

	switch packetType {
	case PacketTypeControl:
		controlType, b, err := ShiftUint[ControlType](b)
		if err != nil {
			return err
		}
		switch controlType {
		case ControlTypeACK:
			seqNum, _, err := ShiftUint[SeqNum](b)
			if err != nil {
				return err
			}
			if s.OnCtrlACK != nil {
				return s.OnCtrlACK(sender, seqNum)
			}
		case ControlTypeSetPeerId:
			peerId, _, err := ShiftUint[PeerId](b)
			if err != nil {
				return err
			}
			if s.OnCtrlSetPeerId != nil {
				return s.OnCtrlSetPeerId(sender, peerId)
			}
		case ControlTypePing:
			if s.OnCtrlPing != nil {
				return s.OnCtrlPing(sender)
			}
		case ControlTypeDisco:
			if s.OnCtrlDisco != nil {
				return s.OnCtrlDisco(sender)
			}
		default:
			return ErrInvalidControlType
		}
	case PacketTypeOriginal:
		if s.OnOriginal != nil {
			return s.OnOriginal(sender, b)
		}
	case PacketTypeReliable:
		seq, b, err := ShiftUint[SeqNum](b)
		if err != nil {
			return err
		}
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
		if s.OnSplit != nil {
			return s.OnSplit(sender, seq, count, index, b)
		}
	default:
		return ErrInvalidPacketType
	}
	return nil
}
