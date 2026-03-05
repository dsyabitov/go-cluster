package cluster

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNodeTags(t *testing.T) {
	n := NodeTags{}
	n["name"] = "value"
	n["address"] = "ip_address"

	assert.Equal(t, "address: ip_address\nname: value", n.String())
}
