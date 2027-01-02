// Package protocol combines reliable packet handling and split packet handling with UDP.
package protocol

import "unsafe"

// ProtocolId is the prefix for every packet, if this doesn't match, the packet is discarded.
const ProtocolId uint32 = 0x7ba304f9

// ProtocolVersion is incremented on breaking changes.
const ProtocolVersion uint32 = 0

const WindowSize int = 100
const WindowCycle int = (1 << (SizeofSeqNum * 8)) - 4

//#region Types

const SizeofProtocolId = int(unsafe.Sizeof(ProtocolId))
const SizeofProtocolVersion = int(unsafe.Sizeof(ProtocolVersion))

const SizeofPeerId = int(unsafe.Sizeof(PeerId(0)))
const SizeofSeqNum = int(unsafe.Sizeof(SeqNum(0)))
const SizeofChannel = int(unsafe.Sizeof(ChannelId(0)))
const SizeofPacketType = int(unsafe.Sizeof(PacketType(0)))
const SizeofControlType = int(unsafe.Sizeof(ControlType(0)))

const SizeofUint8 = int(unsafe.Sizeof(uint8(0)))
const SizeofUint16 = int(unsafe.Sizeof(uint16(0)))
const SizeofUint32 = int(unsafe.Sizeof(uint32(0)))
const SizeofUint64 = int(unsafe.Sizeof(uint64(0)))

//#endregion Types

// https://en.wikipedia.org/wiki/User_Datagram_Protocol#UDP_datagram_structure

const SizeofPacket int = 1600

const MaxChunkCount int = 1 << 10

const SizeofHeaderPacket = SizeofProtocolId + SizeofPeerId + SizeofChannel
const SizeofPayloadPacket = SizeofPacket - SizeofHeaderPacket

const SizeofHeaderControl = SizeofPacketType + SizeofControlType
const SizeofHeaderOriginal = SizeofPacketType
const SizeofHeaderSplit = SizeofPacketType + SizeofSeqNum + SizeofSeqNum + SizeofSeqNum
const SizeofHeaderReliable = SizeofPacketType + SizeofSeqNum

//#region Control

const SizeofControlACK = SizeofHeaderControl + SizeofSeqNum
const SizeofControlSetPeerId = SizeofHeaderControl + SizeofPeerId
const SizeofControlPing = SizeofHeaderControl
const SizeofControlDisc = SizeofHeaderControl

const SizeofReliableControlACK = SizeofHeaderReliable + SizeofControlACK
const SizeofReliableControlSetPeerId = SizeofHeaderReliable + SizeofControlSetPeerId
const SizeofReliableControlPing = SizeofHeaderReliable + SizeofControlPing
const SizeofReliableControlDisco = SizeofHeaderReliable + SizeofControlDisc

//#endregion Control

const SizeofPayloadOriginal = SizeofPayloadPacket - SizeofHeaderOriginal
const SizeofPayloadSplit = SizeofPayloadPacket - SizeofHeaderSplit
const SizeofPayloadReliableOriginal = SizeofPayloadOriginal - SizeofHeaderReliable
const SizeofPayloadReliableSplit = SizeofPayloadSplit - SizeofHeaderReliable
