package cluster

import (
	"errors"
	"fmt"

	"github.com/bwmarrin/snowflake"
)

type messageCodec struct {
	node *snowflake.Node
}

func (c *messageCodec) decode(buf []byte) (header messageHeader, msg Message, err error) {
	if len(buf) < headerLen+1 {
		return header, msg, errors.New("buffer length too small")
	}
	header = decodeHeader(buf)

	if header.version != currentVersion {
		return header, msg, fmt.Errorf("unknow header version %d", header.version)
	}

	parser, err := MessageRepo.get(header.msgID)
	if err != nil {
		return header, nil, err
	}

	msg, err = parser.Parse(buf[headerLen:])
	return header, msg, err
}

func (c *messageCodec) encode(sendType messageType, msg Message) []byte {
	header := newMessageHeader(sendType, msg.ID(), c.node)
	headerData := encodeHeader(header)
	msgData := msg.Encode()
	res := make([]byte, len(headerData)+len(msgData))
	copy(res, headerData)
	copy(res[len(headerData):], msgData)
	return res
}
