package cluster

import (
	"fmt"
	"sync"
)

type messageRepo struct {
	messages map[uint16]Message
	m        sync.Mutex
}

func (m *messageRepo) Register(msg Message) {
	m.m.Lock()
	defer m.m.Unlock()
	if _, ok := m.messages[msg.ID()]; ok {
		panic(fmt.Sprintf("message %d already registered", msg.ID()))
	}
	m.messages[msg.ID()] = msg
}

func (m *messageRepo) get(id uint16) (Message, error) {
	m.m.Lock()
	defer m.m.Unlock()
	if msg, ok := m.messages[id]; ok {
		return msg, nil
	}
	return nil, fmt.Errorf("message %d not found", id)
}
