// Package protocol contains the networking protocol in its most basic form. Declares packets, sizes, utility functions.
//
// Everything is little-endian.
//
// The protocol is built on UDP.
package protocol

import (
	"encoding/binary"
	"fmt"
	"net"
	"unsafe"
)

// AppendUint appends to the end of the buffer the given unsigned integer.
func AppendUint[T ~uint8 | ~uint16 | ~uint32 | ~uint64](b []byte, value T) []byte {
	switch unsafe.Sizeof(value) {
	case 1:
		return append(b, byte(value))
	case 2:
		return binary.LittleEndian.AppendUint16(b, uint16(value))
	case 4:
		return binary.LittleEndian.AppendUint32(b, uint32(value))
	case 8:
		return binary.LittleEndian.AppendUint64(b, uint64(value))
	default:
		panic("unsupported integer size")
	}
}

// ShiftUintUnsafe removes the starting bytes from a buffer and returns it as an unsigned integer, and returns the shortened slice.
func ShiftUintUnsafe[T ~uint8 | ~uint16 | ~uint32 | ~uint64](b []byte) (T, []byte) {
	var value T
	switch unsafe.Sizeof(value) {
	case 1:
		return T(b[0]), b[1:]
	case 2:
		return T(binary.LittleEndian.Uint16(b)), b[2:]
	case 4:
		return T(binary.LittleEndian.Uint32(b)), b[4:]
	case 8:
		return T(binary.LittleEndian.Uint64(b)), b[8:]
	default:
		panic("unsupported integer size")
	}
}

// ShiftUint removes the starting bytes from a buffer and returns it as an unsigned integer, and returns the shortened slice. Also has length checks.
func ShiftUint[T ~uint8 | ~uint16 | ~uint32 | ~uint64](b []byte) (T, []byte, error) {
	var value T
	size := int(unsafe.Sizeof(value))

	if len(b) < size {
		return 0, b, ErrPacketTooSmall
	}

	switch size {
	case 1:
		return T(b[0]), b[1:], nil
	case 2:
		return T(binary.LittleEndian.Uint16(b)), b[2:], nil
	case 4:
		return T(binary.LittleEndian.Uint32(b)), b[4:], nil
	case 8:
		return T(binary.LittleEndian.Uint64(b)), b[8:], nil
	default:
		panic("unsupported integer size")
	}
}

// WriteWithHeader writes a payload with the protocol header to the connection.
func WriteWithHeader(conn *net.UDPConn, senderId PeerId, channel Channel, payload []byte) (int, error) {
	n := SizeofHeaderPacket + len(payload)

	if n > SizeofPacket {
		return 0, fmt.Errorf("%w: %d > %d", ErrPacketTooLarge, n, SizeofPacket)
	}
	if n < SizeofHeaderPacket+SizeofPacketType {
		return 0, fmt.Errorf("%w: %d < %d", ErrPacketTooSmall, n, SizeofHeaderPacket+SizeofPacketType)
	}

	b := make([]byte, 0, n)
	b = AppendUint(b, ProtocolId)
	b = AppendUint(b, senderId)
	b = AppendUint(b, channel)
	b = append(b, payload...)
	return conn.Write(b)
}

// ReadWithHeader reads from the connection, and returns the header plus the payload.
func ReadWithHeader(conn *net.UDPConn) (sender PeerId, channel Channel, payload []byte, err error) {
	// Using UDP, as long as no packets are lost, each write corresponds to one read.

	b := make([]byte, SizeofPacket)
	n, err := conn.Read(b)
	if err != nil {
		return 0, 0, nil, err
	}
	if n < SizeofHeaderPacket+SizeofPacketType {
		return 0, 0, nil, fmt.Errorf("%w: %d < %d", ErrPacketTooSmall, n, SizeofHeaderPacket+SizeofPacketType)
	}
	b = b[:n]

	prot, b := ShiftUintUnsafe[uint32](b)
	if prot != ProtocolId {
		return 0, 0, nil, ErrInvalidProtocolId
	}
	sender, b = ShiftUintUnsafe[PeerId](b)
	cha, b := ShiftUintUnsafe[Channel](b)
	return sender, cha, b, nil
}
