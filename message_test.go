package cluster

import (
	"testing"

	"github.com/bwmarrin/snowflake"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMessageE(t *testing.T) {
	n, err := snowflake.NewNode(1)
	require.NoError(t, err)
	c := messageCodec{
		node: n,
	}

	msg := testIntMessage{value: 12343}

	buf := c.encode(typeBroadcast, &msg)
	header, msgI, err := c.decode(buf)
	require.NoError(t, err)
	require.Equal(t, currentVersion, header.version)
	require.Equal(t, typeBroadcast, header.sendType)

	msg2, ok := msgI.(*testIntMessage)
	require.True(t, ok)
	assert.Equal(t, msg.value, msg2.value)
	buf[0] = 0xFF
	_, _, err = c.decode(buf)
	require.Error(t, err)
}
