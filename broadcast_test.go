package cluster

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBroadcast(t *testing.T) {
	b := broadcast{
		finished: make(chan any, 1),
		message:  []byte("hello"),
	}

	res := b.Message()
	assert.Equal(t, "hello", string(res))
	b.Finished()
	<-b.finished
}
