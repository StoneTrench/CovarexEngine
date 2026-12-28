package protocol

import (
	"errors"
	"io"
)

// SeqSender is a stateful reliable packet sender.
type SeqSender struct {
	window  SndWindow
	channel Channel
}

func NewSender(channel Channel) SeqSender {
	wind, err := NewSndWindow(WindowSize, WindowCycle)
	if err != nil {
		panic(err)
	}
	s := SeqSender{
		window:  wind,
		channel: channel,
	}
	return s
}

func (s *SeqSender) OnCtrlACK(sender PeerId, seq SeqNum) error {
	err := s.window.Accept(int(seq))
	if err != nil {
		return err
	}
	s.window.SkipAccepted()
	return nil
}
func (s *SeqSender) Poll(conn io.Writer, senderId PeerId) error {
	pck, seq := s.window.Poll()

	var err_list []error
	for i := range pck {
		err := s.implSendReliable(conn, pck[i], senderId, SeqNum(seq[i]))
		if err != nil {
			err_list = append(err_list, err)
		}
	}

	return errors.Join(err_list...)
}

func (s *SeqSender) implSendReliable(conn io.Writer, b []byte, senderId PeerId, seq SeqNum) error {
	pck := make([]byte, 0, len(b)+SizeofHeaderReliable)
	pck = AppendUint(pck, PacketTypeReliable)
	pck = AppendUint(pck, seq)
	pck = append(pck, b...)
	_, err := WriteWithHeader(conn, senderId, s.channel, pck)
	return err
}
func (s *SeqSender) SendReliable(conn io.Writer, b []byte, senderId PeerId) error {
	seq, err := s.window.Submit(b)
	if err != nil {
		return err
	}
	return s.implSendReliable(conn, b, senderId, SeqNum(seq))
}
