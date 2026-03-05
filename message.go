package cluster

import (
	"sync"
)

type Message interface {
	Parse(buf []byte) (Message, error)
	Encode() []byte
	ID() uint16
}

var MessageRepo = messageRepo{
	messages: map[uint16]Message{},
	m:        sync.Mutex{},
}
