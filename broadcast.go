package cluster

import (
	"github.com/hashicorp/memberlist"
)

type broadcast struct {
	finished chan any
	message  []byte
}

func (b *broadcast) Invalidates(prev memberlist.Broadcast) bool {
	return false
}

func (b *broadcast) Message() []byte {
	return b.message
}

func (b *broadcast) Finished() {
	b.finished <- struct{}{}
}
