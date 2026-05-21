package cluster

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNodeTags(t *testing.T) {
	n := NodeTags{}
	n["name"] = "value"
	n["address"] = "ip_address"

	assert.JSONEq(t, `{"address":"ip_address","name":"value"}`, n.String())

	n1, err := n.FromString(n.String())
	require.NoError(t, err)
	assert.Equal(t, n1["name"], n["name"])
	assert.Equal(t, n1["address"], n["address"])
}
