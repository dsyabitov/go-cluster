package cluster

import (
	"encoding/binary"
	"fmt"

	"github.com/bwmarrin/snowflake"
)

type messageType uint8

const (
	currentVersion = uint8(1)
	typeBroadcast  = messageType(1)
	typeAddressed  = messageType(2)
	headerLen      = 12
)

func (m messageType) String() string {
	switch m {
	case typeBroadcast:
		return "broadcast"
	case typeAddressed:
		return "addressed"
	default:
		return fmt.Sprintf("unknown %d", m)
	}
}

type messageHeader struct {
	version  uint8
	sendType messageType
	msgID    uint16
	ID       int64
}

func (h messageHeader) String() string {
	return fmt.Sprintf("ver: %d, sendType: %s, msgID: %d, id: %s", h.version, h.sendType, h.msgID, snowflake.ParseInt64(h.ID))
}

func newMessageHeader(msgType messageType, msgID uint16, n *snowflake.Node) messageHeader {
	res := messageHeader{
		version:  currentVersion,
		sendType: msgType,
		msgID:    msgID,
		ID:       n.Generate().Int64(),
	}
	return res
}

func encodeHeader(h messageHeader) []byte {
	buf := make([]byte, 2, headerLen) //nolint:mnd //по коду и так понятно
	buf[0] = h.version
	buf[1] = byte(h.sendType)
	buf = binary.LittleEndian.AppendUint16(buf, h.msgID)
	buf, err := binary.Append(buf, binary.LittleEndian, h.ID)
	if err != nil {
		panic(err)
	}
	return buf
}

func decodeHeader(buf []byte) messageHeader {
	var id int64
	_, err := binary.Decode(buf[4:], binary.LittleEndian, &id)
	if err != nil {
		panic(err)
	}

	res := messageHeader{
		version:  buf[0],
		sendType: messageType(buf[1]),
		msgID:    binary.LittleEndian.Uint16(buf[2:]),
		ID:       id,
	}
	return res
}
