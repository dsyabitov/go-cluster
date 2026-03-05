package cluster

import (
	"encoding/binary"
)

type testIntMessage struct {
	value uint32
}

func (t *testIntMessage) Parse(buf []byte) (Message, error) {
	v := binary.LittleEndian.Uint32(buf)
	return &testIntMessage{v}, nil
}

func (t *testIntMessage) Encode() []byte {
	buf := make([]byte, 4)
	binary.LittleEndian.PutUint32(buf, t.value)
	return buf
}

func (t *testIntMessage) ID() uint16 {
	return 2
}

type testStringMessage struct {
	value string
}

func (t *testStringMessage) Parse(buf []byte) (Message, error) {
	return &testStringMessage{string(buf)}, nil
}

func (t *testStringMessage) Encode() []byte {
	return []byte(t.value)
}

func (t *testStringMessage) ID() uint16 {
	return 3
}
