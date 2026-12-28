package protocol

import (
	"bytes"
	"errors"
	"time"
)

type SeqReceiver struct {
	window       RecWindow
	splitPackets map[SeqNum]*chunkFragment

	sendACK   func(sender PeerId, seq SeqNum) error
	onHandle  func(sender PeerId, d []byte) error
	onPayload func(sender PeerId, d []byte) error
}
type chunkFragment struct {
	LastReceived time.Time
	Remaining    SeqNum
	Payloads     [][]byte
}

func NewReceiver(
	sendACK func(target PeerId, seq SeqNum) error,
	onHandle func(sender PeerId, d []byte) error,
	onPayload func(sender PeerId, d []byte) error,
) SeqReceiver {
	wind, err := NewRecWindow(WindowSize, WindowCycle)
	if err != nil {
		panic(err)
	}
	s := SeqReceiver{
		window:       wind,
		splitPackets: make(map[SeqNum]*chunkFragment),

		sendACK:   sendACK,
		onHandle:  onHandle,
		onPayload: onPayload,
	}
	return s
}

func (s *SeqReceiver) OnReliable(sender PeerId, seq SeqNum, b []byte) error {
	var err_list []error
	if err := s.window.Submit(b, int(seq)); err != nil {
		err_list = append(err_list, err)
	} else {
		err := s.sendACK(sender, seq)
		if err != nil {
			err_list = append(err_list, err)
		}
	}
	for _, p := range s.window.Poll() {
		err := s.onHandle(sender, p)
		if err != nil {
			err_list = append(err_list, err)
		}
	}
	return errors.Join(err_list...)
}

func (s *SeqReceiver) OnSplit(sender PeerId, seq, count, index SeqNum, b []byte) error {
	payload, assembled, err := s.assembleSplit(seq, count, index, b)
	if err != nil {
		return err
	}
	if assembled {
		return s.onPayload(sender, payload)
	}
	return nil
}
func (s *SeqReceiver) assembleSplit(sequence, count, index SeqNum, b []byte) ([]byte, bool, error) {
	if count <= 0 {
		return nil, false, ErrChunkCountTooSmall
	}
	if int(count) > MaxChunkCount {
		return nil, false, ErrChunkCountTooLarge
	}
	if index >= count {
		return nil, false, ErrChunkIndexTooLarge
	}

	frag, exists := s.splitPackets[sequence]
	if !exists {
		frag = &chunkFragment{
			Remaining: count,
			Payloads:  make([][]byte, count),
		}
		s.splitPackets[sequence] = frag
	}

	if int(count) != len(frag.Payloads) {
		return nil, false, ErrChunkCountMismatch
	}

	if frag.Remaining == 0 {
		return nil, false, nil
	}

	if frag.Payloads[index] == nil {
		frag.LastReceived = time.Now()
		frag.Payloads[index] = bytes.Clone(b)
		frag.Remaining--
	}

	if frag.Remaining == 0 {
		delete(s.splitPackets, sequence)
		return bytes.Join(frag.Payloads, nil), true, nil
	}

	return nil, false, nil
}
