package cluster

import (
	"testing"

	"github.com/bwmarrin/snowflake"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMessageHeaderEncodeDecode(t *testing.T) {
	const msgID = uint16(22)
	n, err := snowflake.NewNode(1)
	require.NoError(t, err)

	h := newMessageHeader(typeBroadcast, msgID, n)
	buf := encodeHeader(h)
	h1 := decodeHeader(buf)

	assert.Equal(t, h.msgID, h1.msgID)
	assert.Equal(t, h.version, h1.version)
	assert.Equal(t, h.sendType, h1.sendType)
	assert.Equal(t, h.ID, h1.ID)

	assert.Equal(t, currentVersion, h.version)
	assert.Equal(t, msgID, h.msgID)
	assert.Equal(t, typeBroadcast, h.sendType)
}
