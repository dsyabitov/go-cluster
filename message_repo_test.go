package cluster

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMessageRepo(t *testing.T) {
	defer func() {
		err := recover()
		assert.NotNil(t, err)
	}()

	r := messageRepo{
		messages: map[uint16]Message{},
		m:        sync.Mutex{},
	}

	m := testIntMessage{}

	r.Register(&m)
	msg, err := r.get(m.ID())
	require.NoError(t, err)
	assert.NotEqual(t, &m, &msg)

	_, err = r.get(1)
	require.Error(t, err)
	r.Register(&m)
}
