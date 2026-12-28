package protocol

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"
)

type Peer struct {
	conn io.ReadWriter
	id   PeerId

	sender   []SeqSender
	receiver []SeqReceiver
	router   []Router

	onPayload func(senderId PeerId, b []byte) error
	onDisco   func(senderId PeerId) error

	lastPing time.Time
}

func NewPeer(
	log *slog.Logger,
	conn io.ReadWriter,
	channels int,
	onPayload func(senderId PeerId, b []byte) error,
	onDisco func(senderId PeerId) error,
) *Peer {
	if onPayload == nil {
		panic("payload callback was nil")
	}
	if onDisco == nil {
		panic("disco callback was nil")
	}
	if channels <= 0 {
		panic("there must be at least one channel")
	}

	p := &Peer{
		conn: conn,

		sender:   make([]SeqSender, channels),
		receiver: make([]SeqReceiver, channels),
		router:   make([]Router, channels),

		onPayload: onPayload,
		onDisco:   onDisco,
	}
	for i := range channels {
		ch := Channel(i)
		s := &p.sender[i]
		r := &p.receiver[i]
		h := &p.router[i]

		h.Log = log.With("channel", ch)

		h.OnOriginal = p.onPayload
		h.OnSplit = r.OnSplit
		h.OnReliable = r.OnReliable

		h.OnCtrlACK = s.OnCtrlACK

		h.OnCtrlSetPeerId = p.onSetPeerId
		h.OnCtrlPing = func(sender PeerId) error {
			return p.onPing(sender, ch)
		}
		h.OnCtrlDisco = p.onDisco

		*s = NewSender(ch)
		*r = NewReceiver(
			func(target PeerId, seq SeqNum) error {
				return p.sendACK(ch, seq)
			},
			h.Handle,
			p.onPayload,
		)
	}
	return p
}

func (p *Peer) GetLastPing() time.Time {
	return p.lastPing
}

func (p *Peer) sendACK(ch Channel, seq SeqNum) error {
	pck := make([]byte, 0, SizeofControlACK)
	pck = AppendUint(pck, PacketTypeControl)
	pck = AppendUint(pck, ControlTypeACK)
	pck = AppendUint(pck, seq)
	_, err := WriteWithHeader(p.conn, p.id, ch, pck)
	return err
}
func (p *Peer) sendPing(ch Channel) error {
	pck := make([]byte, 0, SizeofControlPing)
	pck = AppendUint(pck, PacketTypeControl)
	pck = AppendUint(pck, ControlTypePing)
	_, err := WriteWithHeader(p.conn, p.id, ch, pck)
	return err
}

func (p *Peer) onSetPeerId(senderId PeerId, newPeerId PeerId) error {
	if senderId != PeerIdServer {
		return fmt.Errorf("non server peer attempted to set our peer id")
	}
	p.id = newPeerId
	return nil
}
func (p *Peer) onPing(senderId PeerId, ch Channel) error {
	p.lastPing = time.Now()
	if senderId != PeerIdServer {
		return p.sendPing(ch)
	}
	return nil
}

func (p *Peer) Read() error {
	sender, channel, payload, err := ReadWithHeader(p.conn)
	if err != nil {
		if errors.Is(err, os.ErrDeadlineExceeded) {
			return nil
		}
		return err
	}
	if channel >= Channel(len(p.router)) {
		return fmt.Errorf("invalid channel")
	}
	return p.router[channel].Handle(sender, payload)
}
func (p *Peer) Poll() error {
	var err_list []error
	for i := range p.sender {
		err := p.sender[i].Poll(p.conn, p.id)
		if err != nil {
			err_list = append(err_list, err)
		}
	}
	return errors.Join(err_list...)
}

func (p *Peer) SendReliable(ch Channel, b []byte) error {
	if len(b) <= SizeofPayloadReliableOriginal {
		pck := make([]byte, 0, len(b)+SizeofHeaderOriginal)
		pck = AppendUint(pck, PacketTypeOriginal)
		pck = append(pck, b...)
		return p.sender[ch].SendReliable(p.conn, pck, p.id)
	}
	return ErrPacketTooLarge
}
