// Package packet contains a packet builder buffer.
package packet

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"unsafe"
)

var (
	ErrPacketTooSmall = fmt.Errorf("cannot remove value from too small packet")
)

type PacketBuf struct {
	body []byte
}

func Allocate(capacity int) PacketBuf {
	return PacketBuf{
		body: make([]byte, 0, capacity),
	}
}
func Wrap(data []byte) PacketBuf {
	return PacketBuf{
		body: data,
	}
}

func (p *PacketBuf) Len() int {
	return len(p.body)
}
func (p *PacketBuf) Cap() int {
	return cap(p.body)
}

func (p *PacketBuf) Append8(v uint8) {
	p.body = append(p.body, v)
}
func (p *PacketBuf) Append16(v uint16) {
	p.body = binary.LittleEndian.AppendUint16(p.body, v)
}
func (p *PacketBuf) Append32(v uint32) {
	p.body = binary.LittleEndian.AppendUint32(p.body, v)
}
func (p *PacketBuf) Append64(v uint64) {
	p.body = binary.LittleEndian.AppendUint64(p.body, v)
}
func (p *PacketBuf) AppendBytes(b []byte) {
	p.body = append(p.body, b...)
}

func (p *PacketBuf) Consume8() (uint8, error) {
	if p.Len() < 1 {
		return 0, ErrPacketTooSmall
	}
	return p.UnsafeConsume8(), nil
}
func (p *PacketBuf) Consume16() (uint16, error) {
	if p.Len() < 2 {
		return 0, ErrPacketTooSmall
	}
	return p.UnsafeConsume16(), nil
}
func (p *PacketBuf) Consume32() (uint32, error) {
	if p.Len() < 4 {
		return 0, ErrPacketTooSmall
	}
	return p.UnsafeConsume32(), nil
}
func (p *PacketBuf) Consume64() (uint64, error) {
	if p.Len() < 8 {
		return 0, ErrPacketTooSmall
	}
	return p.UnsafeConsume64(), nil
}
func (p *PacketBuf) ConsumeBytes(n int) ([]byte, error) {
	if p.Len() < n {
		return nil, ErrPacketTooSmall
	}
	return p.UnsafeConsumeBytes(n), nil
}

func (p *PacketBuf) UnsafeConsume8() uint8 {
	v := p.body[0]
	p.body = p.body[1:]
	return v
}
func (p *PacketBuf) UnsafeConsume16() uint16 {
	v := binary.LittleEndian.Uint16(p.body)
	p.body = p.body[2:]
	return v
}
func (p *PacketBuf) UnsafeConsume32() uint32 {
	v := binary.LittleEndian.Uint32(p.body)
	p.body = p.body[4:]
	return v
}
func (p *PacketBuf) UnsafeConsume64() uint64 {
	v := binary.LittleEndian.Uint64(p.body)
	p.body = p.body[8:]
	return v
}
func (p *PacketBuf) UnsafeConsumeBytes(n int) []byte {
	v := p.body[:n]
	p.body = p.body[n:]
	return v
}

func (p *PacketBuf) ConsumeRemaining() []byte {
	return p.UnsafeConsumeBytes(p.Len())
}

func (p *PacketBuf) String() string {
	return fmt.Sprintf("packet[%d](%s)", p.Len(), hex.EncodeToString(p.body))
}

func Append[T ~uint8 | ~uint16 | ~uint32 | ~uint64](p *PacketBuf, v T) {
	size := unsafe.Sizeof(v)

	switch size {
	case 1:
		p.Append8(uint8(v))
	case 2:
		p.Append16(uint16(v))
	case 4:
		p.Append32(uint32(v))
	case 8:
		p.Append64(uint64(v))
	}
}
func UnsafeConsume[T ~uint8 | ~uint16 | ~uint32 | ~uint64](p *PacketBuf) T {
	var v T
	size := unsafe.Sizeof(v)

	switch size {
	case 1:
		v = T(p.UnsafeConsume8())
	case 2:
		v = T(p.UnsafeConsume16())
	case 4:
		v = T(p.UnsafeConsume32())
	case 8:
		v = T(p.UnsafeConsume64())
	}
	return v
}
func Consume[T ~uint8 | ~uint16 | ~uint32 | ~uint64](p *PacketBuf) (T, error) {
	var v T
	size := unsafe.Sizeof(v)
	if uintptr(p.Len()) < size {
		return v, ErrPacketTooSmall
	}

	switch size {
	case 1:
		v = T(p.UnsafeConsume8())
	case 2:
		v = T(p.UnsafeConsume16())
	case 4:
		v = T(p.UnsafeConsume32())
	case 8:
		v = T(p.UnsafeConsume64())
	}
	return v, nil
}
